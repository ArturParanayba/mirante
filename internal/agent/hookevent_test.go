package agent

import "testing"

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
