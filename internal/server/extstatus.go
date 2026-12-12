package server

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/ArturParanayba/mirante/internal/model"
)

// StatusPages are the public status pages the "Status externo" widget can show. Only these addresses are read:
// the widget names them by id, never by address.
var StatusPages = []struct{ ID, Name, URL string }{
	{"anthropic", "Anthropic", "https://status.claude.com"},
	{"openai", "OpenAI", "https://status.openai.com"},
	{"github", "GitHub", "https://www.githubstatus.com"},
	{"cloudflare", "Cloudflare", "https://www.cloudflarestatus.com"},
	{"vercel", "Vercel", "https://www.vercel-status.com"},
	{"supabase", "Supabase", "https://status.supabase.com"},
	{"npm", "npm", "https://status.npmjs.org"},
}

var defaultStatus = []string{"anthropic", "openai", "github"}

// wantedStatus lists the pages the status widgets of the layout ask for, in order and without repeats.
func wantedStatus(l model.Layout) []string {
	var out []string
	seen := map[string]bool{}
	for _, p := range l.Pages {
		for _, c := range p.Cols {
			for _, w := range c.Items {
				if w.Type != "status" {
					continue
				}
				ids := strings.FieldsFunc(strings.ToLower(w.Cfg["providers"]), func(r rune) bool { return r == ',' || r == ' ' || r == ';' })
				if len(ids) == 0 {
					ids = defaultStatus
				}
				for _, id := range ids {
					if !seen[id] && statusPage(id) >= 0 {
						seen[id] = true
						out = append(out, id)
					}
				}
			}
		}
	}
	return out
}

func statusPage(id string) int {
	for i, p := range StatusPages {
		if p.ID == id {
			return i
		}
	}
	return -1
}

// watchStatus reads each wanted page every 3 minutes (a page just added to the layout right away).
func (h *Hub) watchStatus(ctx context.Context) {
	for {
		h.mu.Lock()
		want := wantedStatus(h.layout)
		due := []string{}
		for _, id := range want {
			if s, ok := h.ext[id]; !ok || time.Since(time.UnixMilli(s.At)) > 3*time.Minute {
				due = append(due, id)
			}
		}
		h.mu.Unlock()
		for _, id := range due {
			st := readStatus(ctx, id)
			h.mu.Lock()
			old, had := h.ext[id]
			h.ext[id] = st
			h.mu.Unlock()
			if !had || old.State != st.State || old.Desc != st.Desc || len(old.Incidents) != len(st.Incidents) {
				h.changed()
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(15 * time.Second):
		}
	}
}

func readStatus(ctx context.Context, id string) model.ExtStatus {
	p := StatusPages[statusPage(id)]
	st := model.ExtStatus{ID: id, Name: p.Name, URL: p.URL, State: "off", Desc: "não consegui ler a página de status", Incidents: []model.Incident{}, Comps: []string{}, At: time.Now().UnixMilli()}
	cctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(cctx, http.MethodGet, p.URL+"/api/v2/summary.json", nil)
	req.Header.Set("User-Agent", "Mirante")
	res, err := httpc.Do(req)
	if err != nil {
		return st
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return st
	}
	var d struct {
		Status struct {
			Indicator   string `json:"indicator"`
			Description string `json:"description"`
		} `json:"status"`
		Components []struct {
			Name   string `json:"name"`
			Status string `json:"status"`
			Group  bool   `json:"group"`
		} `json:"components"`
		Incidents []struct {
			Name      string    `json:"name"`
			Impact    string    `json:"impact"`
			Status    string    `json:"status"`
			UpdatedAt time.Time `json:"updated_at"`
		} `json:"incidents"`
		Maint []struct {
			Name   string `json:"name"`
			Status string `json:"status"`
		} `json:"scheduled_maintenances"`
	}
	if json.NewDecoder(io.LimitReader(res.Body, 8<<20)).Decode(&d) != nil {
		return st
	}
	st.State = map[string]string{"none": "ok", "minor": "minor", "major": "major", "critical": "major", "maintenance": "maint"}[d.Status.Indicator]
	if st.State == "" {
		st.State = "minor"
	}
	st.Desc = clip(d.Status.Description, 120)
	if st.State == "ok" {
		for _, m := range d.Maint {
			if m.Status == "in_progress" {
				st.State, st.Desc = "maint", "Manutenção: "+clip(m.Name, 100)
			}
		}
	}
	for _, in := range d.Incidents {
		if len(st.Incidents) < 5 {
			st.Incidents = append(st.Incidents, model.Incident{Name: clip(in.Name, 160), Impact: in.Impact, Status: in.Status, Updated: in.UpdatedAt.UnixMilli()})
		}
	}
	for _, c := range d.Components {
		if c.Status != "" && c.Status != "operational" && !c.Group && len(st.Comps) < 8 {
			st.Comps = append(st.Comps, clip(c.Name, 60))
		}
	}
	return st
}

func (h *Hub) extList() []model.ExtStatus {
	out := []model.ExtStatus{}
	for _, id := range wantedStatus(h.layout) {
		if s, ok := h.ext[id]; ok {
			out = append(out, s)
		}
	}
	return out
}

func clip(s string, n int) string {
	r := []rune(strings.TrimSpace(s))
	if len(r) <= n {
		return string(r)
	}
	return string(r[:n-1]) + "…"
}
