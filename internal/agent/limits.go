package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/ArturParanayba/mirante/internal/model"
)

type claudeCreds struct {
	OAuth struct {
		AccessToken      string `json:"accessToken"`
		ExpiresAt        int64  `json:"expiresAt"`
		SubscriptionType string `json:"subscriptionType"`
		RateLimitTier    string `json:"rateLimitTier"`
	} `json:"claudeAiOauth"`
}

// readClaudeCreds reads Claude Code's sign-in without changing it: the token is only read, never refreshed
// (Claude Code refreshes it itself).
func readClaudeCreds(ctx context.Context) (*claudeCreds, error) {
	var raw []byte
	if runtime.GOOS == "darwin" {
		ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
		raw, _ = exec.CommandContext(ctx, "/usr/bin/security", "find-generic-password", "-s", "Claude Code-credentials", "-w").Output()
	}
	if len(raw) == 0 {
		h, _ := os.UserHomeDir()
		raw, _ = os.ReadFile(filepath.Join(h, ".claude", ".credentials.json"))
	}
	if len(raw) == 0 {
		return nil, errors.New("Claude Code não está conectado aqui")
	}
	c := &claudeCreds{}
	if json.Unmarshal(raw, c) != nil || c.OAuth.AccessToken == "" {
		return nil, errors.New("credencial do Claude Code ilegível")
	}
	return c, nil
}

func planLabel(sub, tier string) string {
	p := map[string]string{"max": "Max", "pro": "Pro", "team": "Team", "enterprise": "Enterprise"}[sub]
	if p == "" {
		p = sub
	}
	for _, x := range []string{"20x", "5x"} {
		if strings.Contains(tier, x) {
			p += " " + x
		}
	}
	return p
}

var errRetryLater = errors.New("limite de consultas")

// claudeLimits calls the endpoint behind Claude Code's /usage.
func claudeLimits(ctx context.Context) ([]model.Limit, time.Duration, error) {
	c, err := readClaudeCreds(ctx)
	if err != nil {
		return nil, 0, err
	}
	if c.OAuth.ExpiresAt > 0 && time.UnixMilli(c.OAuth.ExpiresAt).Before(time.Now().Add(time.Minute)) {
		return nil, 0, errors.New("token vencido: o Claude Code renova quando rodar")
	}
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.anthropic.com/api/oauth/usage", nil)
	req.Header.Set("Authorization", "Bearer "+c.OAuth.AccessToken)
	req.Header.Set("anthropic-beta", "oauth-2025-04-20")
	req.Header.Set("User-Agent", "Mirante")
	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.Proxy = nil
	res, err := (&http.Client{Timeout: 15 * time.Second, Transport: tr}).Do(req)
	if err != nil {
		return nil, 0, errors.New("sem conexão com a Anthropic")
	}
	defer res.Body.Close()
	if res.StatusCode == 429 || res.StatusCode == 503 {
		wait := 5 * time.Minute
		if s, err := strconv.Atoi(res.Header.Get("Retry-After")); err == nil && s > 0 {
			wait = time.Duration(s) * time.Second
		}
		return nil, wait, errRetryLater
	}
	if res.StatusCode != 200 {
		return nil, 0, fmt.Errorf("HTTP %d", res.StatusCode)
	}
	b, _ := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	var r struct {
		Limits []struct {
			Kind     string   `json:"kind"`
			Percent  *float64 `json:"percent_precise"`
			Pct      float64  `json:"percent"`
			ResetsAt string   `json:"resets_at"`
			IsActive *bool    `json:"is_active"`
			Scope    *struct {
				Model *struct {
					DisplayName string `json:"display_name"`
				} `json:"model"`
			} `json:"scope"`
		} `json:"limits"`
		FiveHour *struct {
			Utilization float64 `json:"utilization"`
			ResetsAt    string  `json:"resets_at"`
		} `json:"five_hour"`
	}
	if json.Unmarshal(b, &r) != nil {
		return nil, 0, errors.New("resposta da Anthropic inválida")
	}
	plan, now := planLabel(c.OAuth.SubscriptionType, c.OAuth.RateLimitTier), time.Now().UnixMilli()
	var out []model.Limit
	hasSession := false
	for _, l := range r.Limits {
		used := l.Pct
		if l.Percent != nil {
			used = *l.Percent
		}
		reset, _ := time.Parse(time.RFC3339Nano, l.ResetsAt)
		lim := model.Limit{Tool: "claude", Key: l.Kind, Used: round1(used), ResetsAt: reset.UnixMilli(), Plan: plan, At: now}
		switch l.Kind {
		case "session":
			lim.Label, lim.WindowSec, hasSession = "5 horas", 5*3600, true
		case "weekly_all":
			lim.Label, lim.WindowSec = "Semanal", 7*86400
		case "weekly_scoped":
			name := "modelo"
			if l.Scope != nil && l.Scope.Model != nil && l.Scope.Model.DisplayName != "" {
				name = l.Scope.Model.DisplayName
				lim.Key += "_" + strings.ToLower(name)
			}
			lim.Label, lim.WindowSec = name, 7*86400 // short: "Claude · Fable" fits on one line; the reset date shows it is weekly
		default:
			continue
		}
		out = append(out, lim)
	}
	// no 5-hour window is open until the next message: show it empty, resetting 5 hours from now
	if !hasSession {
		used, reset := 0.0, time.Now().Add(5*time.Hour)
		if r.FiveHour != nil {
			used = r.FiveHour.Utilization
			if t, err := time.Parse(time.RFC3339Nano, r.FiveHour.ResetsAt); err == nil {
				reset = t
			}
		}
		out = append([]model.Limit{{Tool: "claude", Key: "session", Label: "5 horas", Used: round1(used), WindowSec: 5 * 3600,
			ResetsAt: reset.UnixMilli(), Plan: plan, At: now}}, out...)
	}
	return out, 0, nil
}
