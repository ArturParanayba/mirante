package agent

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/ArturParanayba/mirante/internal/model"
)

func codexHome() string {
	if d := os.Getenv("CODEX_HOME"); d != "" {
		return d
	}
	h, _ := os.UserHomeDir()
	return filepath.Join(h, ".codex")
}

// codexSessions lists recent threads from Codex's own database, opened read-only through the sqlite3 tool.
func codexSessions(ctx context.Context, now time.Time) []model.Session {
	db := filepath.Join(codexHome(), "state_5.sqlite")
	if _, err := os.Stat(db); err != nil {
		return nil
	}
	if _, err := exec.LookPath("sqlite3"); err != nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	since := now.Add(-12 * time.Hour).UnixMilli()
	q := fmt.Sprintf(`select id, cwd, coalesce(name,'') name, title, tokens_used, coalesce(git_branch,'') branch, coalesce(model,'') model,
		coalesce(reasoning_effort,'') effort, coalesce(updated_at_ms, updated_at*1000) upd, coalesce(created_at_ms, created_at*1000) crt,
		coalesce(originator,'') orig, coalesce(source,'') src from threads where archived=0 and coalesce(updated_at_ms, updated_at*1000) > %d
		order by upd desc limit 10`, since)
	out, err := exec.CommandContext(ctx, "sqlite3", "-readonly", "-json", "file:"+db+"?mode=ro", q).Output()
	if err != nil {
		return nil
	}
	var rows []struct {
		ID, Cwd, Name, Title, Branch, Model, Effort, Orig, Src string
		Tokens                                                 int64 `json:"tokens_used"`
		Upd                                                    int64
		Crt                                                    int64
	}
	if len(strings.TrimSpace(string(out))) == 0 || json.Unmarshal(out, &rows) != nil {
		return nil
	}
	var list []model.Session
	for _, r := range rows {
		title := r.Name
		if title == "" {
			title, _, _ = strings.Cut(strings.TrimSpace(strings.TrimLeft(r.Title, "# ")), "\n")
		}
		st := "idle"
		switch age := now.Sub(time.UnixMilli(r.Upd)); {
		case age < 90*time.Second:
			st = "work"
		case age < 30*time.Minute:
			st = "done"
		}
		m := r.Model
		if r.Effort != "" {
			m += " · " + r.Effort
		}
		list = append(list, model.Session{ID: r.ID, Tool: "codex", Cwd: r.Cwd, Project: filepath.Base(r.Cwd), Title: clip(title, 120),
			Branch: r.Branch, Model: m, Status: st, StartedAt: r.Crt, LastAt: r.Upd, Tokens: r.Tokens, Where: codexWhere(r.Orig, r.Src)})
	}
	return list
}

// codexLimits asks the signed-in Codex CLI for the account's quota through `codex app-server` (JSON-RPC on stdio).
func codexLimits(ctx context.Context) ([]model.Limit, error) {
	bin, err := exec.LookPath("codex")
	if err != nil {
		return nil, errors.New("codex não encontrado")
	}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, "app-server")
	cmd.Stderr = io.Discard
	in, _ := cmd.StdinPipe()
	outp, _ := cmd.StdoutPipe()
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	defer func() { _ = in.Close(); _ = cmd.Process.Kill(); _ = cmd.Wait() }()
	send := func(v any) { b, _ := json.Marshal(v); _, _ = in.Write(append(b, '\n')) }
	sc := bufio.NewScanner(outp)
	sc.Buffer(make([]byte, 1<<20), 8<<20)
	wait := func(id int) (json.RawMessage, error) {
		for sc.Scan() {
			var m struct {
				ID     *int            `json:"id"`
				Method string          `json:"method"`
				Result json.RawMessage `json:"result"`
				Error  json.RawMessage `json:"error"`
			}
			if json.Unmarshal(sc.Bytes(), &m) != nil || m.ID == nil || *m.ID != id || m.Method != "" {
				continue
			}
			if len(m.Error) > 0 {
				return nil, errors.New("codex recusou")
			}
			return m.Result, nil
		}
		return nil, errors.New("codex fechou sem responder")
	}
	send(map[string]any{"id": 1, "method": "initialize", "params": map[string]any{"clientInfo": map[string]string{"name": "mirante", "title": "Mirante", "version": "0.1"}}})
	if _, err := wait(1); err != nil {
		return nil, err
	}
	send(map[string]any{"method": "initialized"})
	send(map[string]any{"id": 2, "method": "account/rateLimits/read"})
	res, err := wait(2)
	if err != nil {
		return nil, err
	}
	type window struct {
		UsedPercent        *float64 `json:"usedPercent"`
		WindowDurationMins int64    `json:"windowDurationMins"`
		ResetsAt           int64    `json:"resetsAt"`
	}
	type rate struct {
		Primary   *window `json:"primary"`
		Secondary *window `json:"secondary"`
		PlanType  string  `json:"planType"`
	}
	var r struct {
		ByID       map[string]rate `json:"rateLimitsByLimitId"`
		RateLimits *rate           `json:"rateLimits"`
	}
	if json.Unmarshal(res, &r) != nil {
		return nil, errors.New("resposta do codex inválida")
	}
	rl, ok := r.ByID["codex"]
	if !ok && r.RateLimits != nil {
		rl = *r.RateLimits
	}
	now := time.Now().UnixMilli()
	plan := strings.ReplaceAll(rl.PlanType, "_", " ")
	if plan != "" {
		plan = strings.ToUpper(plan[:1]) + plan[1:]
	}
	var out []model.Limit
	for _, w := range []*window{rl.Primary, rl.Secondary} {
		if w == nil || w.UsedPercent == nil {
			continue
		}
		key, label := "w"+fmt.Sprint(w.WindowDurationMins), fmt.Sprintf("%d h", w.WindowDurationMins/60)
		switch w.WindowDurationMins {
		case 300:
			key, label = "5h", "5 horas"
		case 10080:
			key, label = "week", "Semanal"
		}
		out = append(out, model.Limit{Tool: "codex", Key: key, Label: label, Used: round1(*w.UsedPercent), WindowSec: w.WindowDurationMins * 60,
			ResetsAt: w.ResetsAt * 1000, Plan: plan, At: now})
	}
	if len(out) == 0 {
		return nil, errors.New("codex não informou limites")
	}
	return out, nil
}
