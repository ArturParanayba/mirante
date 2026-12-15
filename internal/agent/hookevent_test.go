package agent

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestNormalize(t *testing.T) {
	cases := []struct {
		tool string
		in   map[string]any
		want string
		ok   bool
	}{
		{"gemini", map[string]any{"session_id": "a", "hook_event_name": "BeforeAgent", "prompt": "x"}, "work", true},
		{"gemini", map[string]any{"session_id": "a", "hook_event_name": "Notification", "notification_type": "ToolPermission"}, "wait", true},
		{"copilot", map[string]any{"sessionId": "b", "hookName": "agentStop"}, "done", true},
		{"copilot", map[string]any{"sessionId": "b", "hookName": "notification", "notification_type": "shell_completed"}, "", false},
		{"grok", map[string]any{"sessionId": "c", "hookEventName": "session_end"}, "end", true},
		{"grok", map[string]any{"sessionId": "c", "hookEventName": "notification", "notificationType": "permission_prompt"}, "wait", true},
		{"cursor", map[string]any{"conversation_id": "d", "hook_event_name": "stop", "workspace_roots": []any{"/w"}}, "done", true},
		{"antigravity", map[string]any{"conversationId": "e", "hookEventName": "Stop", "fullyIdle": false}, "", false},
		{"antigravity", map[string]any{"conversationId": "e", "hookEventName": "SessionStart"}, "idle", true},
		{"gemini", map[string]any{"hook_event_name": "BeforeAgent"}, "", false}, // no session
	}
	for i, c := range cases {
		ev, ok := normalize(c.tool, c.in)
		if ok != c.ok || (ok && ev.Status != c.want) {
			t.Errorf("caso %d: ok=%v status=%q", i, ok, ev.Status)
		}
	}
	if ev, _ := normalize("cursor", map[string]any{"conversation_id": "d", "hook_event_name": "stop", "workspace_roots": []any{"/w"}}); ev.Cwd != "/w" {
		t.Errorf("cwd do Cursor: %q", ev.Cwd)
	}
}

func TestAlwaysChoices(t *testing.T) {
	in := []json.RawMessage{
		json.RawMessage(`{"type":"addRules","rules":[{"toolName":"Bash","ruleContent":"npm run test:*"}],"behavior":"allow","destination":"localSettings"}`),
		json.RawMessage(`{"type":"setMode","mode":"bypassPermissions","destination":"session"}`),
		json.RawMessage(`{"type":"removeRules","rules":[{"toolName":"Bash"}],"behavior":"deny","destination":"userSettings"}`),
		json.RawMessage(`{"type":"addRules","rules":[{"toolName":"Bash","ruleContent":"rm -rf /"}],"behavior":"deny","destination":"session"}`),
		json.RawMessage(`{"type":"setMode","mode":"acceptEdits","destination":"session"}`),
		json.RawMessage(`{"type":"addDirectories","directories":["/tmp/x"],"destination":"lugarNenhum"}`),
		json.RawMessage(`não é json`),
	}
	raw, labels := alwaysChoices(in)
	want := []string{"Bash(npm run test:*) · neste projeto, neste computador", "Aceitar todas as edições · nesta sessão"}
	if len(raw) != 2 || strings.Join(labels, "|") != strings.Join(want, "|") {
		t.Fatalf("escolhas erradas: %q", labels)
	}
	if string(raw[0]) != string(in[0]) || string(raw[1]) != string(in[4]) {
		t.Fatal("a regra devolvida tem de ser a sugestão do Claude Code, sem mudança")
	}
}
