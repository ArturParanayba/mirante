package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/ArturParanayba/mirante/internal/model"
)

// services reads Docker every 30 seconds and the CI of each configured repository every 5 minutes.
func (a *Agent) servicesLoop(ctx context.Context) {
	var ci []model.Service
	var ciAt time.Time
	for {
		var out []model.Service
		if d := dockerService(ctx, a.cfg); d != nil {
			out = append(out, *d)
		}
		if len(a.cfg.CI) > 0 && time.Since(ciAt) > 5*time.Minute {
			ci, ciAt = ciServices(ctx, a.cfg.CI), time.Now()
		}
		out = append(out, ci...)
		a.mu.Lock()
		a.services = out
		a.mu.Unlock()
		select {
		case <-ctx.Done():
			return
		case <-time.After(30 * time.Second):
		}
	}
}

// recentExit matches the Status of a container that stopped less than a day ago: "Exited (1) 5 minutes ago".
var recentExit = regexp.MustCompile(`^Exited \((\d+)\) (Less than a second|\d+ seconds?|About a minute|\d+ minutes?|About an hour|\d+ hours?) ago`)

// dockerService sums up the containers: running ones and the ones that stopped with an error in the last day. Old
// stopped containers are left out. Nil when Docker is not installed or switched off in the config.
func dockerService(ctx context.Context, c *Config) *model.Service {
	if c.Docker != nil && !*c.Docker {
		return nil
	}
	bin, err := exec.LookPath("docker")
	if err != nil {
		return nil
	}
	now := time.Now().UnixMilli()
	s := &model.Service{ID: "docker", Kind: "docker", Name: "Docker", At: now}
	cctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	b, err := exec.CommandContext(cctx, bin, "ps", "-a", "--format", "{{.Names}}\t{{.State}}\t{{.Status}}\t{{.Image}}").Output()
	if err != nil {
		s.State, s.Detail = "off", "Docker não está rodando"
		return s
	}
	run, bad := 0, 0
	for _, line := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		f := strings.Split(line, "\t")
		if len(f) < 4 {
			continue
		}
		name, state, status, image := f[0], f[1], f[2], f[3]
		it := model.ServiceItem{Name: name, Detail: status + " · " + image}
		switch {
		case state == "running" && strings.Contains(status, "(unhealthy)"):
			it.State = "fail"
			bad++
		case state == "running" && strings.Contains(status, "(health: starting)"):
			it.State = "warn"
		case state == "running":
			it.State = "ok"
		case state == "restarting":
			it.State = "warn"
		default:
			m := recentExit.FindStringSubmatch(status)
			if m == nil || m[1] == "0" {
				continue // finished normally, or stopped long ago
			}
			it.State = "fail"
			bad++
		}
		if state == "running" || state == "restarting" {
			run++
		}
		s.Items = append(s.Items, it)
	}
	rank := map[string]int{"fail": 0, "warn": 1, "ok": 2}
	sort.SliceStable(s.Items, func(i, j int) bool { return rank[s.Items[i].State] < rank[s.Items[j].State] })
	if len(s.Items) > 40 {
		s.Items = s.Items[:40]
	}
	switch {
	case bad > 0:
		s.State, s.Detail = "fail", fmt.Sprintf("%d com problema · %d rodando", bad, run)
	case run == 0:
		s.State, s.Detail = "off", "nenhum container rodando"
	default:
		s.State, s.Detail = "ok", fmt.Sprintf("%d rodando", run)
	}
	return s
}

var repoName = regexp.MustCompile(`^[A-Za-z0-9_.-]{1,100}/[A-Za-z0-9_.-]{1,100}$`)

// ciServices reads the last GitHub Actions run of each repository with the gh CLI (already signed in on this
// computer). A repository gh can't read shows as gray with the reason.
func ciServices(ctx context.Context, repos []string) []model.Service {
	bin, err := exec.LookPath("gh")
	if err != nil {
		return nil
	}
	var out []model.Service
	for _, r := range repos {
		if !repoName.MatchString(r) {
			continue
		}
		short := r[strings.Index(r, "/")+1:]
		s := model.Service{ID: "ci:" + r, Kind: "ci", Name: short, At: time.Now().UnixMilli(), URL: "https://github.com/" + r + "/actions"}
		cctx, cancel := context.WithTimeout(ctx, 20*time.Second)
		b, err := exec.CommandContext(cctx, bin, "run", "list", "-R", r, "--limit", "1",
			"--json", "workflowName,displayTitle,status,conclusion,headBranch,url,createdAt,updatedAt").Output()
		cancel()
		var runs []struct {
			WorkflowName, DisplayTitle, Status, Conclusion, HeadBranch, URL string
			CreatedAt, UpdatedAt                                            time.Time
		}
		if err != nil || json.Unmarshal(b, &runs) != nil {
			s.State, s.Detail = "off", "o gh não conseguiu ler este repositório"
			out = append(out, s)
			continue
		}
		if len(runs) == 0 {
			s.State, s.Detail = "off", "nenhuma execução de CI"
			out = append(out, s)
			continue
		}
		run := runs[0]
		if strings.HasPrefix(run.URL, "https://github.com/") && model.ValidURL(run.URL) {
			s.URL = run.URL
		}
		s.Since = run.CreatedAt.UnixMilli()
		switch {
		case run.Status != "completed":
			s.State = "run"
		case run.Conclusion == "success" || run.Conclusion == "skipped" || run.Conclusion == "neutral":
			s.State = "ok"
		case run.Conclusion == "cancelled":
			s.State = "warn"
		default:
			s.State = "fail"
		}
		word := map[string]string{"run": "rodando", "ok": "passou", "warn": "cancelado", "fail": "falhou"}[s.State]
		s.Detail = fmt.Sprintf("%s %s · %s", run.WorkflowName, word, run.HeadBranch)
		s.Items = []model.ServiceItem{{Name: run.DisplayTitle, State: s.State, Detail: run.WorkflowName + " · " + run.HeadBranch}}
		out = append(out, s)
	}
	return out
}
