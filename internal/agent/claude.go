package agent

import (
	"bufio"
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"time"

	"github.com/ArturParanayba/mirante/internal/model"
)

// claudeSessions reads Claude Code's live-session registry (~/.claude/sessions/<pid>.json) and the end of each
// session's transcript. Nothing is written.
type claudeReader struct {
	home  string
	cache map[string]*transcript // by transcript path
	paths map[string]string      // session id → transcript path
}

type transcript struct {
	mod  time.Time
	size int64
	info transcriptInfo
}

type transcriptInfo struct {
	model, title, branch, lastMsg, cwd string
	ctx                                int64
	lastAssistant, lastPrompt          time.Time
	firstAt                            time.Time
	tools                              []model.ToolUse
}

func newClaudeReader() *claudeReader {
	h, _ := os.UserHomeDir()
	return &claudeReader{home: filepath.Join(h, ".claude"), cache: map[string]*transcript{}, paths: map[string]string{}}
}

type liveSession struct {
	PID             int    `json:"pid"`
	SessionID       string `json:"sessionId"`
	Cwd             string `json:"cwd"`
	StartedAt       int64  `json:"startedAt"`
	Status          string `json:"status"`
	StatusUpdatedAt int64  `json:"statusUpdatedAt"`
	Name            string `json:"name"`
	Entrypoint      string `json:"entrypoint"`
}

func alive(pid int) bool {
	if pid <= 0 {
		return false
	}
	err := syscall.Kill(pid, 0)
	return err == nil || err == syscall.EPERM
}

func (c *claudeReader) sessions(now time.Time) []model.Session {
	if _, err := os.Stat(filepath.Join(c.home, "sessions")); err != nil {
		return c.recent(now)
	}
	files, _ := filepath.Glob(filepath.Join(c.home, "sessions", "*.json"))
	var out []model.Session
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		var ls liveSession
		if json.Unmarshal(b, &ls) != nil || ls.SessionID == "" || !alive(ls.PID) {
			continue
		}
		s := model.Session{ID: ls.SessionID, Tool: "claude", Cwd: ls.Cwd, Project: filepath.Base(ls.Cwd), Title: ls.Name,
			StartedAt: ls.StartedAt, LastAt: ls.StatusUpdatedAt, CtxMax: 200000, Where: claudeWhere(ls.Entrypoint)}
		if t := c.read(ls.SessionID); t != nil {
			i := t.info
			s.Model, s.Branch, s.LastMsg, s.CtxUsed, s.Tools = prettyModel(i.model), i.branch, i.lastMsg, i.ctx, i.tools
			if i.title != "" {
				s.Title = i.title
			}
			if s.CtxUsed > 200000 || strings.Contains(i.model, "[1m]") {
				s.CtxMax = 1000000
			}
			if t.mod.UnixMilli() > s.LastAt { // the transcript's last write is the last real activity
				s.LastAt = t.mod.UnixMilli()
			}
			ls.Status = strings.ToLower(ls.Status)
			switch {
			case ls.Status == "busy" || ls.Status == "running" || ls.Status == "working":
				s.Status = "work"
			case ls.Status == "idle" || ls.Status == "":
				if i.lastAssistant.After(i.lastPrompt) && now.Sub(i.lastAssistant) < 30*time.Minute {
					s.Status = "done"
				} else {
					s.Status = "idle"
				}
			default: // waiting for permission or for an answer
				s.Status = "wait"
			}
		} else {
			s.Status = map[bool]string{true: "work", false: "idle"}[ls.Status == "busy"]
		}
		out = append(out, s)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].LastAt > out[j].LastAt })
	return out
}

func (c *claudeReader) read(id string) *transcript {
	p := c.paths[id]
	if p == "" {
		m, _ := filepath.Glob(filepath.Join(c.home, "projects", "*", id+".jsonl"))
		if len(m) == 0 {
			return nil
		}
		p = m[0]
		c.paths[id] = p
	}
	st, err := os.Stat(p)
	if err != nil {
		delete(c.paths, id)
		return nil
	}
	t := c.cache[p]
	if t != nil && t.mod.Equal(st.ModTime()) && t.size == st.Size() {
		return t
	}
	info, ok := readTail(p, 768<<10)
	if !ok {
		return t
	}
	t = &transcript{mod: st.ModTime(), size: st.Size(), info: info}
	c.cache[p] = t
	return t
}

type rec struct {
	Type      string          `json:"type"`
	Timestamp time.Time       `json:"timestamp"`
	Cwd       string          `json:"cwd"`
	GitBranch string          `json:"gitBranch"`
	AITitle   string          `json:"aiTitle"`
	IsMeta    bool            `json:"isMeta"`
	Message   json.RawMessage `json:"message"`
}

type msg struct {
	Role    string          `json:"role"`
	Model   string          `json:"model"`
	Content json.RawMessage `json:"content"`
	Usage   *struct {
		Input       int64 `json:"input_tokens"`
		CacheRead   int64 `json:"cache_read_input_tokens"`
		CacheCreate int64 `json:"cache_creation_input_tokens"`
		Output      int64 `json:"output_tokens"`
	} `json:"usage"`
}

type part struct {
	Type  string          `json:"type"`
	Text  string          `json:"text"`
	Name  string          `json:"name"`
	Input json.RawMessage `json:"input"`
}

// readTail reads the last n bytes of a transcript: enough for the latest message, model and tools.
func readTail(p string, n int64) (transcriptInfo, bool) {
	var info transcriptInfo
	f, err := os.Open(p)
	if err != nil {
		return info, false
	}
	defer f.Close()
	st, _ := f.Stat()
	off := max(st.Size()-n, 0)
	if _, err := f.Seek(off, io.SeekStart); err != nil {
		return info, false
	}
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 16<<20)
	first := off > 0
	for sc.Scan() {
		if first { // a partial line
			first = false
			continue
		}
		line := sc.Bytes()
		if !bytes.Contains(line, []byte(`"type":"assistant"`)) && !bytes.Contains(line, []byte(`"type":"user"`)) && !bytes.Contains(line, []byte(`"ai-title"`)) {
			continue
		}
		var r rec
		if json.Unmarshal(line, &r) != nil {
			continue
		}
		if r.Cwd != "" {
			info.cwd = r.Cwd
		}
		if r.GitBranch != "" && r.GitBranch != "HEAD" {
			info.branch = r.GitBranch
		}
		switch r.Type {
		case "ai-title":
			info.title = r.AITitle
		case "user":
			var m msg
			if r.IsMeta || json.Unmarshal(r.Message, &m) != nil {
				continue
			}
			var s string
			if json.Unmarshal(m.Content, &s) == nil && s != "" && !strings.HasPrefix(s, "<") {
				info.lastPrompt = r.Timestamp
			} else {
				var parts []part
				if json.Unmarshal(m.Content, &parts) == nil {
					for _, x := range parts {
						if x.Type == "text" && !strings.HasPrefix(x.Text, "<") {
							info.lastPrompt = r.Timestamp
						}
					}
				}
			}
		case "assistant":
			var m msg
			if json.Unmarshal(r.Message, &m) != nil {
				continue
			}
			if m.Model != "" && m.Model != "<synthetic>" {
				info.model = m.Model
			}
			if m.Usage != nil {
				info.ctx = m.Usage.Input + m.Usage.CacheRead + m.Usage.CacheCreate + m.Usage.Output
			}
			var parts []part
			if json.Unmarshal(m.Content, &parts) != nil {
				continue
			}
			for _, x := range parts {
				switch x.Type {
				case "text":
					if t := strings.TrimSpace(x.Text); t != "" {
						info.lastMsg = clip(t, 600)
						info.lastAssistant = r.Timestamp
					}
				case "tool_use":
					info.tools = append(info.tools, model.ToolUse{At: r.Timestamp.UnixMilli(), Name: x.Name, Detail: toolDetail(x.Input)})
					if len(info.tools) > 8 {
						info.tools = info.tools[1:]
					}
				}
			}
		}
	}
	for i, j := 0, len(info.tools)-1; i < j; i, j = i+1, j-1 {
		info.tools[i], info.tools[j] = info.tools[j], info.tools[i]
	}
	return info, true
}

func toolDetail(in json.RawMessage) string {
	var m map[string]any
	_ = json.Unmarshal(in, &m)
	for _, k := range []string{"command", "file_path", "path", "pattern", "url", "query", "description", "prompt"} {
		if s, ok := m[k].(string); ok && s != "" {
			return clip(strings.ReplaceAll(s, "\n", " "), 140)
		}
	}
	return ""
}

func clip(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n]) + "…"
}

// prettyModel: "claude-opus-5-5" → "Opus 5.5".
func prettyModel(m string) string {
	m = strings.TrimSuffix(strings.TrimPrefix(m, "claude-"), "[1m]")
	f := strings.Split(m, "-")
	if len(f) < 2 {
		return m
	}
	name := strings.ToUpper(f[0][:1]) + f[0][1:]
	var nums []string
	for _, x := range f[1:] {
		if len(x) <= 2 {
			nums = append(nums, x)
		}
	}
	return strings.TrimSpace(name + " " + strings.Join(nums, "."))
}

// recent is for Claude Code versions without the live-session registry: transcripts written in the last 6 hours.
func (c *claudeReader) recent(now time.Time) []model.Session {
	files, _ := filepath.Glob(filepath.Join(c.home, "projects", "*", "*.jsonl"))
	var out []model.Session
	for _, f := range files {
		st, err := os.Stat(f)
		if err != nil || now.Sub(st.ModTime()) > 6*time.Hour {
			continue
		}
		id := strings.TrimSuffix(filepath.Base(f), ".jsonl")
		c.paths[id] = f
		t := c.read(id)
		if t == nil || t.info.cwd == "" {
			continue
		}
		i := t.info
		s := model.Session{ID: id, Tool: "claude", Cwd: i.cwd, Project: filepath.Base(i.cwd), Title: i.title, Model: prettyModel(i.model),
			Branch: i.branch, LastMsg: i.lastMsg, CtxUsed: i.ctx, CtxMax: 200000, Tools: i.tools, LastAt: st.ModTime().UnixMilli()}
		if s.CtxUsed > 200000 {
			s.CtxMax = 1000000
		}
		switch age := now.Sub(st.ModTime()); {
		case age < 90*time.Second:
			s.Status = "work"
		case i.lastAssistant.After(i.lastPrompt) && age < 30*time.Minute:
			s.Status = "done"
		default:
			s.Status = "idle"
		}
		out = append(out, s)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].LastAt > out[j].LastAt })
	if len(out) > 10 {
		out = out[:10]
	}
	return out
}
