package agent

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/ArturParanayba/mirante/internal/model"
)

// Hook is the PermissionRequest hook of Claude Code and Codex. It shows the request on the iPad and prints the
// answer. Any problem (no config, server down, no answer in time) prints nothing: the request is then answered in
// the terminal, as without Mirante. It never writes an "always allow" rule.
func Hook(tool string) int {
	raw, err := io.ReadAll(io.LimitReader(os.Stdin, 4<<20))
	if err != nil {
		return 0
	}
	if IsEventTool(tool) {
		eventHook(tool, raw)
		return 0
	}
	var in struct {
		SessionID      string          `json:"session_id"`
		TranscriptPath string          `json:"transcript_path"`
		Cwd            string          `json:"cwd"`
		ToolName       string          `json:"tool_name"`
		ToolInput      json.RawMessage `json:"tool_input"`
	}
	if json.Unmarshal(raw, &in) != nil || in.ToolName == "ExitPlanMode" {
		return 0
	}
	if in.ToolName == "AskUserQuestion" {
		questionEvent(tool, in.SessionID, in.ToolInput)
		return 0
	}
	cfg, err := LoadConfig()
	if err != nil {
		return 0
	}
	said := ""
	if in.TranscriptPath != "" && strings.HasSuffix(in.TranscriptPath, ".jsonl") {
		if info, ok := readTail(in.TranscriptPath, 256<<10); ok {
			said = info.lastMsg
		}
	}
	timeout := cfg.ApprovalTimeoutSec
	if timeout <= 0 || timeout > 3000 {
		timeout = 540
	}
	body, _ := json.Marshal(model.ApprovalRequest{Tool: tool, Session: in.SessionID, Cwd: in.Cwd, ToolName: in.ToolName,
		Input: in.ToolInput, Said: said, TimeoutSec: timeout})
	c, err := cfg.client(time.Duration(timeout+15) * time.Second)
	if err != nil {
		return 0
	}
	req, _ := http.NewRequest(http.MethodPost, strings.TrimRight(cfg.Server, "/")+"/agent/v1/approvals", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+cfg.Token)
	req.Header.Set("Content-Type", "application/json")
	res, err := c.Do(req)
	if err != nil {
		return 0
	}
	defer res.Body.Close()
	var ans model.ApprovalAnswer
	if res.StatusCode != 200 || json.NewDecoder(io.LimitReader(res.Body, 4096)).Decode(&ans) != nil {
		return 0
	}
	var decision any
	switch ans.Decision {
	case "allow":
		decision = map[string]string{"behavior": "allow"}
	case "deny":
		decision = map[string]string{"behavior": "deny", "message": "Negado pelo painel Mirante (iPad)."}
	default:
		return 0
	}
	out, _ := json.Marshal(map[string]any{"hookSpecificOutput": map[string]any{"hookEventName": "PermissionRequest", "decision": decision}})
	fmt.Println(string(out))
	return 0
}
