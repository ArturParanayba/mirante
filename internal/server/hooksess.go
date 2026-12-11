package server

import (
	"net/http"
	"path/filepath"
	"regexp"
	"time"

	"github.com/ArturParanayba/mirante/internal/model"
)

// Sessions of tools followed by hooks (Gemini CLI, Copilot CLI, Grok Build, Cursor, Antigravity) live here, in
// memory, next to the sessions the collectors read from files. Questions (AskUserQuestion) are kept per session.

type hookSess struct {
	s   model.Session
	tty string
	at  time.Time
}

type question struct {
	text    string
	options []string
	at      time.Time
}

var (
	toolRe    = regexp.MustCompile(`^[a-z]{2,16}$`)
	hookIDRe  = regexp.MustCompile(`^[A-Za-z0-9._:-]{1,80}$`)
	hookTTYRe = regexp.MustCompile(`^ttys?\d{1,4}$|^pts/\d{1,4}$`)
	whereRe   = regexp.MustCompile(`^[a-z]{0,16}$`)
)

func hookKey(machine, tool, id string) string { return machine + "\x00" + tool + "\x00" + id }

func (s *srv) hookEvent(w http.ResponseWriter, r *http.Request) {
	var ev model.HookEvent
	if !readJSON(w, r, 16<<10, &ev) {
		return
	}
	if !toolRe.MatchString(ev.Tool) || !hookIDRe.MatchString(ev.Session) || (ev.TTY != "" && !hookTTYRe.MatchString(ev.TTY)) || !whereRe.MatchString(ev.Where) {
		fail(w, 400, "evento inválido")
		return
	}
	s.h.hookEvent(agentID(r), ev)
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func (h *Hub) hookEvent(machine string, ev model.HookEvent) {
	h.mu.Lock()
	defer func() { h.mu.Unlock(); h.changed() }()
	now := time.Now()
	if ev.Question != "" {
		h.questions[ev.Session] = question{text: ev.Question, options: ev.Options, at: now}
		return
	}
	k := hookKey(machine, ev.Tool, ev.Session)
	if ev.Status == "end" {
		delete(h.hookSess, k)
		return
	}
	switch ev.Status {
	case "work", "wait", "done", "idle":
	default:
		return
	}
	hs := h.hookSess[k]
	if hs == nil {
		if len(h.hookSess) >= 200 {
			return
		}
		hs = &hookSess{s: model.Session{ID: ev.Session, Tool: ev.Tool, StartedAt: now.UnixMilli()}}
		h.hookSess[k] = hs
	}
	hs.at = now
	hs.s.Status, hs.s.LastAt = ev.Status, now.UnixMilli()
	if ev.Cwd != "" {
		hs.s.Cwd, hs.s.Project = ev.Cwd, filepath.Base(ev.Cwd)
	}
	if hs.s.Title == "" && ev.Title != "" {
		hs.s.Title = ev.Title
	}
	if ev.Msg != "" {
		hs.s.LastMsg = ev.Msg
	}
	if ev.TTY != "" {
		hs.tty = ev.TTY
	}
	if ev.Where != "" {
		hs.s.Where = ev.Where
	}
}

// hookSessions returns a machine's hook sessions, dropping those quiet for 12 hours. Called with h.mu held.
func (h *Hub) hookSessions(machine string, now time.Time) []model.Session {
	var out []model.Session
	for k, hs := range h.hookSess {
		if now.Sub(hs.at) > 12*time.Hour {
			delete(h.hookSess, k)
			continue
		}
		if k[:len(machine)+1] != machine+"\x00" {
			continue
		}
		s := hs.s
		if s.Status == "work" && now.Sub(hs.at) > 30*time.Minute {
			s.Status = "idle" // a finish event was lost
		}
		out = append(out, s)
	}
	return out
}

// hookTarget finds where to bring a hook session's window from. Called with h.mu held.
func (h *Hub) hookTarget(machine, id string) (kind, value string, ok bool) {
	for k, hs := range h.hookSess {
		if hs.s.ID != id || k[:len(machine)+1] != machine+"\x00" {
			continue
		}
		if hs.tty != "" {
			return "tty", hs.tty, true
		}
		if hs.s.Where != "" && hs.s.Where != "terminal" {
			return "app", hs.s.Where, true
		}
	}
	return "", "", false
}
