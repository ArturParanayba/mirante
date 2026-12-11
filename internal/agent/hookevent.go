package agent

import (
	"bytes"
	"encoding/json"
	"net/http"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/ArturParanayba/mirante/internal/model"
)

// eventTools are the tools followed by lifecycle hooks (`mirante hook <tool>`): their hooks cannot answer permission
// prompts, so Mirante only shows their sessions.
var eventTools = map[string]bool{"gemini": true, "copilot": true, "grok": true, "cursor": true, "antigravity": true}

func IsEventTool(t string) bool { return eventTools[t] }

// first returns the first non-empty string among the keys (tools name the same field differently).
func first(m map[string]any, keys ...string) string {
	for _, k := range keys {
		switch v := m[k].(type) {
		case string:
			if v != "" {
				return v
			}
		case []any:
			if len(v) > 0 {
				if s, ok := v[0].(string); ok && s != "" {
					return s
				}
			}
		}
	}
	return ""
}

// normalize maps one hook call of any tool to a session change. ok is false for events Mirante ignores.
func normalize(tool string, m map[string]any) (ev model.HookEvent, ok bool) {
	ev.Tool = tool
	ev.Session = first(m, "session_id", "sessionId", "conversation_id", "conversationId")
	ev.Cwd = first(m, "cwd", "workspaceRoot", "workspace_roots", "workspacePaths")
	name := strings.ToLower(strings.ReplaceAll(first(m, "hook_event_name", "hookEventName", "hookName"), "_", ""))
	note := strings.ToLower(first(m, "notification_type", "notificationType"))
	switch name {
	case "sessionstart":
		ev.Status = "idle"
		ev.Title = first(m, "initialPrompt")
	case "sessionend":
		ev.Status = "end"
	case "beforeagent", "userpromptsubmit", "userpromptsubmitted", "beforesubmitprompt", "preinvocation":
		ev.Status = "work"
		ev.Title = first(m, "prompt")
	case "afteragent", "stop", "agentstop", "stopfailure", "stopcancelled", "afteragentresponse":
		ev.Status = "done"
		ev.Msg = first(m, "prompt_response", "lastAssistantMessage", "last_assistant_message", "text")
		if v, has := m["fullyIdle"].(bool); has && !v {
			return ev, false // Antigravity: still working in the background
		}
	case "notification":
		switch {
		case strings.Contains(note, "permission"), strings.Contains(note, "elicitation"):
			ev.Status = "wait"
			ev.Msg = first(m, "message")
		case note == "idle_prompt", note == "agent_idle", note == "agent_completed", note == "task_complete":
			ev.Status = "done"
		default:
			return ev, false
		}
	default:
		return ev, false
	}
	if ev.Session == "" {
		return ev, false
	}
	ev.Title, ev.Msg = clip(ev.Title, 120), clip(ev.Msg, 400)
	return ev, true
}

// myTTY is the terminal this process (and so the tool that ran the hook) belongs to.
func myTTY() string {
	out, err := exec.Command("/bin/ps", "-o", "tty=", "-p", strconv.Itoa(os.Getpid())).Output()
	t := strings.TrimSpace(string(out))
	if err != nil || !ttyRe.MatchString(t) {
		return ""
	}
	return t
}

// sendEvent posts a session change to the server and gives up quickly: a hook must never slow the tool down.
func sendEvent(ev model.HookEvent) {
	cfg, err := LoadConfig()
	if err != nil {
		return
	}
	c, err := cfg.client(3 * time.Second)
	if err != nil {
		return
	}
	body, _ := json.Marshal(ev)
	req, _ := http.NewRequest(http.MethodPost, strings.TrimRight(cfg.Server, "/")+"/agent/v1/events", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+cfg.Token)
	req.Header.Set("Content-Type", "application/json")
	if res, err := c.Do(req); err == nil {
		res.Body.Close()
	}
}

// eventHook handles a lifecycle hook call. It prints nothing: every tool reads an empty answer as "go on".
func eventHook(tool string, raw []byte) {
	// Grok also loads ~/.cursor/hooks.json: its calls there are already reported by Grok's own hook.
	if tool == "cursor" && os.Getenv("GROK_HOOK_EVENT") != "" {
		return
	}
	var m map[string]any
	if json.Unmarshal(raw, &m) != nil {
		return
	}
	ev, ok := normalize(tool, m)
	if !ok {
		return
	}
	if ev.TTY = myTTY(); ev.TTY != "" {
		ev.Where = "terminal"
	} else if tool == "cursor" {
		ev.Where = "cursor"
	}
	sendEvent(ev)
}

// questionEvent reports an AskUserQuestion of Claude Code (the tablet shows it; the answer is given on the computer).
func questionEvent(tool, session string, input json.RawMessage) {
	var in struct {
		Questions []struct {
			Question string `json:"question"`
			Options  []struct {
				Label string `json:"label"`
			} `json:"options"`
		} `json:"questions"`
	}
	if json.Unmarshal(input, &in) != nil || len(in.Questions) == 0 {
		return
	}
	q := in.Questions[0]
	ev := model.HookEvent{Tool: tool, Session: session, Status: "wait", Question: clip(q.Question, 400)}
	for _, o := range q.Options {
		if len(ev.Options) < 6 {
			ev.Options = append(ev.Options, clip(o.Label, 60))
		}
	}
	sendEvent(ev)
}
