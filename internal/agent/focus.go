package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// where says in which app a session runs, from what Claude Code and Codex record about it.
func claudeWhere(entrypoint string) string {
	switch entrypoint {
	case "cli":
		return "terminal"
	case "claude-vscode":
		return "vscode"
	case "claude-desktop":
		return "claude"
	}
	return ""
}

func codexWhere(originator, source string) string {
	switch {
	case strings.Contains(strings.ToLower(originator), "desktop"):
		return "chatgpt"
	case source == "vscode":
		return "vscode"
	case source == "cli" || originator == "codex_cli_rs":
		return "terminal"
	}
	return ""
}

var (
	sessionIDRe = regexp.MustCompile(`^[0-9a-fA-F-]{8,64}$`)
	ttyRe       = regexp.MustCompile(`^ttys\d{1,4}$`)
)

// focusSession brings the window of a session to the front. The iPad sends only the session id; everything else
// (process, terminal, folder) is looked up here, on the computer.
func (a *Agent) focusSession(ctx context.Context, tool, id string) (string, error) {
	if runtime.GOOS != "darwin" {
		return "", errors.New("trazer a janela só funciona no Mac")
	}
	switch tool {
	case "tty": // a session followed by hooks: the server sends the terminal the hook ran in
		return focusTerm(ctx, id)
	case "app": // ... or the app it runs in, from a fixed list
		if name, ok := focusApps[id]; ok {
			if err := exec.CommandContext(ctx, "/usr/bin/open", "-a", name).Run(); err != nil {
				return "", fmt.Errorf("não consegui abrir o %s", name)
			}
			return "Abrindo o " + name, nil
		}
		return "", errors.New("app desconhecido")
	}
	if !sessionIDRe.MatchString(id) {
		return "", errors.New("sessão inválida")
	}
	switch tool {
	case "claude":
		return a.focusClaude(ctx, id)
	case "codex":
		return focusCodex(ctx, id)
	}
	return "", errors.New("ferramenta inválida")
}

func (a *Agent) focusClaude(ctx context.Context, id string) (string, error) {
	files, _ := filepath.Glob(filepath.Join(a.claude.home, "sessions", "*.json"))
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		var ls struct {
			PID        int    `json:"pid"`
			SessionID  string `json:"sessionId"`
			Cwd        string `json:"cwd"`
			Entrypoint string `json:"entrypoint"`
		}
		if json.Unmarshal(b, &ls) != nil || ls.SessionID != id || !alive(ls.PID) {
			continue
		}
		switch claudeWhere(ls.Entrypoint) {
		case "terminal":
			return focusTTY(ctx, ls.PID)
		case "vscode":
			return focusVSCode(ctx, ls.Cwd, "vscode://anthropic.claude-code/open?session="+url.QueryEscape(id))
		default:
			return "Abrindo o app Claude", openApp(ctx, "Claude")
		}
	}
	return "", errors.New("essa sessão não está mais aberta no Mac")
}

func focusCodex(ctx context.Context, id string) (string, error) {
	db := filepath.Join(codexHome(), "state_5.sqlite")
	cctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	q := fmt.Sprintf(`select cwd, coalesce(originator,'') orig, coalesce(source,'') src from threads where id='%s'`, id) // id matched sessionIDRe
	out, err := exec.CommandContext(cctx, "sqlite3", "-readonly", "-json", "file:"+db+"?mode=ro", q).Output()
	var rows []struct{ Cwd, Orig, Src string }
	if err != nil || json.Unmarshal(out, &rows) != nil || len(rows) == 0 {
		return "", errors.New("não achei essa sessão do Codex")
	}
	r := rows[0]
	switch codexWhere(r.Orig, r.Src) {
	case "vscode":
		return focusVSCode(ctx, r.Cwd, "")
	case "terminal":
		if pid := codexPID(ctx, r.Cwd); pid > 0 {
			return focusTTY(ctx, pid)
		}
		return "", errors.New("não achei o terminal dessa sessão")
	default:
		return "Abrindo o Codex no app do ChatGPT", openApp(ctx, "ChatGPT")
	}
}

// codexPID finds a codex process running in the folder.
func codexPID(ctx context.Context, cwd string) int {
	out, _ := exec.CommandContext(ctx, "/usr/bin/pgrep", "-x", "codex").Output()
	for _, f := range strings.Fields(string(out)) {
		pid, _ := strconv.Atoi(f)
		b, _ := exec.CommandContext(ctx, "/usr/sbin/lsof", "-a", "-p", f, "-d", "cwd", "-Fn").Output()
		for _, l := range strings.Split(string(b), "\n") {
			if strings.TrimPrefix(l, "n") == cwd && strings.HasPrefix(l, "n") {
				return pid
			}
		}
	}
	return 0
}

// focusVSCode raises the VS Code window of the folder and, for Claude Code, opens the session's panel in it.
func focusVSCode(ctx context.Context, cwd, uri string) (string, error) {
	if st, err := os.Stat(cwd); err != nil || !st.IsDir() {
		return "", errors.New("a pasta da sessão não existe mais")
	}
	if err := run(ctx, 15*time.Second, "/usr/bin/open", "-a", "Visual Studio Code", cwd); err != nil {
		return "", err
	}
	if uri != "" {
		time.Sleep(800 * time.Millisecond) // let the folder's window take focus, so it is the one that gets the link
		if err := run(ctx, 15*time.Second, "/usr/bin/open", uri); err != nil {
			return "", err
		}
	}
	return "Abrindo no VS Code: " + filepath.Base(cwd), nil
}

const focusITerm = `if application "iTerm" is running then
	tell application "iTerm"
		repeat with w in windows
			repeat with t in tabs of w
				repeat with s in sessions of t
					if tty of s is "/dev/%[1]s" then
						select w
						tell t to select
						tell s to select
						activate
						return "iTerm"
					end if
				end repeat
			end repeat
		end repeat
	end tell
end if
if application "Terminal" is running then
	tell application "Terminal"
		repeat with w in windows
			repeat with t in tabs of w
				if tty of t is "/dev/%[1]s" then
					set selected tab of w to t
					set index of w to 1
					activate
					return "Terminal"
				end if
			end repeat
		end repeat
	end tell
end if
return ""`

// focusApps are the apps a hook-followed session may name as where it runs.
var focusApps = map[string]string{"cursor": "Cursor", "vscode": "Visual Studio Code", "claude": "Claude", "chatgpt": "ChatGPT"}

// focusTTY finds the terminal tab that holds the process and brings it forward (iTerm or Terminal).
func focusTTY(ctx context.Context, pid int) (string, error) {
	out, err := exec.CommandContext(ctx, "/bin/ps", "-o", "tty=", "-p", strconv.Itoa(pid)).Output()
	tty := strings.TrimSpace(string(out))
	if err != nil || !ttyRe.MatchString(tty) {
		return "", errors.New("a sessão não está num terminal")
	}
	return focusTerm(ctx, tty)
}

// focusTerm brings forward the iTerm or Terminal tab of a terminal device (ttys003).
func focusTerm(ctx context.Context, tty string) (string, error) {
	if !ttyRe.MatchString(tty) {
		return "", errors.New("terminal inválido")
	}
	app, err := osaOut(ctx, fmt.Sprintf(focusITerm, tty))
	if err != nil {
		return "", fmt.Errorf("o terminal não respondeu (permita a automação do iTerm para o Mirante): %v", err)
	}
	if app = strings.TrimSpace(app); app == "" {
		return "", errors.New("não achei a aba dessa sessão no iTerm nem no Terminal")
	}
	return "Abrindo a sessão no " + app, nil
}
