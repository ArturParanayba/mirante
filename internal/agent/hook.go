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
// the terminal, as without Mirante. "Always allow" only applies one of the rules Claude Code itself suggested for
// this request (permission_suggestions), kept here on the computer: the tablet picks it by number.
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
		SessionID      string            `json:"session_id"`
		TranscriptPath string            `json:"transcript_path"`
		Cwd            string            `json:"cwd"`
		ToolName       string            `json:"tool_name"`
		ToolInput      json.RawMessage   `json:"tool_input"`
		Suggestions    []json.RawMessage `json:"permission_suggestions"`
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
	var always []json.RawMessage
	var labels []string
	if tool == "claude" {
		always, labels = alwaysChoices(in.Suggestions)
	}
	body, _ := json.Marshal(model.ApprovalRequest{Tool: tool, Session: in.SessionID, Cwd: in.Cwd, ToolName: in.ToolName,
		Input: in.ToolInput, Said: said, TimeoutSec: timeout, Always: labels})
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
		if ans.Always >= 1 && ans.Always <= len(always) {
			decision = map[string]any{"behavior": "allow", "updatedPermissions": []json.RawMessage{always[ans.Always-1]}}
		} else {
			decision = map[string]string{"behavior": "allow"}
		}
	case "deny":
		decision = map[string]string{"behavior": "deny", "message": "Negado pelo painel Mirante (iPad)."}
	default:
		return 0
	}
	out, _ := json.Marshal(map[string]any{"hookSpecificOutput": map[string]any{"hookEventName": "PermissionRequest", "decision": decision}})
	fmt.Println(string(out))
	return 0
}

type permSuggestion struct {
	Type  string `json:"type"`
	Rules []struct {
		ToolName    string `json:"toolName"`
		RuleContent string `json:"ruleContent"`
	} `json:"rules"`
	Behavior    string   `json:"behavior"`
	Destination string   `json:"destination"`
	Mode        string   `json:"mode"`
	Directories []string `json:"directories"`
}

var permDest = map[string]string{"session": "nesta sessão", "localSettings": "neste projeto, neste computador",
	"projectSettings": "neste projeto, para todos", "userSettings": "em todos os projetos"}

// alwaysChoices keeps the suggestions the tablet may accept, with a description of each. Only rules that allow
// (or extra folders, or accepting edits): never a broader permission mode, and never removing or replacing rules.
func alwaysChoices(sugg []json.RawMessage) ([]json.RawMessage, []string) {
	var raw []json.RawMessage
	var labels []string
	for _, r := range sugg {
		var s permSuggestion
		if json.Unmarshal(r, &s) != nil || len(raw) >= 6 {
			continue
		}
		dest, ok := permDest[s.Destination]
		if !ok {
			continue
		}
		label := ""
		switch {
		case s.Type == "addRules" && s.Behavior == "allow" && len(s.Rules) > 0:
			names := []string{}
			for _, ru := range s.Rules {
				if ru.ToolName == "" {
					names = nil
					break
				}
				n := ru.ToolName
				if ru.RuleContent != "" {
					n += "(" + ru.RuleContent + ")"
				}
				names = append(names, n)
			}
			if names != nil {
				label = strings.Join(names, ", ") + " · " + dest
			}
		case s.Type == "setMode" && s.Mode == "acceptEdits":
			label = "Aceitar todas as edições · " + dest
		case s.Type == "addDirectories" && len(s.Directories) > 0:
			label = "Liberar " + strings.Join(s.Directories, ", ") + " · " + dest
		}
		if label != "" {
			raw = append(raw, r)
			labels = append(labels, label)
		}
	}
	return raw, labels
}
