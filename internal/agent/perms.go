package agent

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// Perms is what the collector found about the macOS permissions it needs. It is written to
// ~/.local/state/mirante/agent-perms.json for the setup page, which cannot check them itself: run from a terminal,
// the page would be checking the terminal's permissions, not the collector's.
type Perms struct {
	At            int64             `json:"at"`
	Accessibility string            `json:"accessibility"` // ok | denied | unknown
	Automation    map[string]string `json:"automation"`    // app → ok | denied (only apps that were running)
}

func stateDir() string {
	if d := os.Getenv("MIRANTE_STATE"); d != "" {
		return d
	}
	h, _ := os.UserHomeDir()
	return filepath.Join(h, ".local", "state", "mirante")
}

func PermsPath() string { return filepath.Join(stateDir(), "agent-perms.json") }

// ReadPerms returns the last check, or nil.
func ReadPerms() *Perms {
	b, err := os.ReadFile(PermsPath())
	if err != nil {
		return nil
	}
	p := &Perms{}
	if json.Unmarshal(b, p) != nil {
		return nil
	}
	return p
}

func classify(err error, out string) string {
	if err == nil {
		return "ok"
	}
	for _, code := range []string{"-1719", "-25211", "1002", "-1743", "não tem permissão", "not allowed", "não é permitido"} {
		if strings.Contains(out, code) || strings.Contains(err.Error(), code) {
			return "denied"
		}
	}
	return "unknown"
}

// checkPerms reads, without pressing anything, whether the collector may use Accessibility (the window list of the
// front app needs it) and control the apps it automates. It runs when the collector starts.
func checkPerms(ctx context.Context) {
	if runtime.GOOS != "darwin" {
		return
	}
	p := Perms{At: time.Now().UnixMilli(), Automation: map[string]string{}}
	out, err := osaOut(ctx, `tell application "System Events" to count windows of (first application process whose frontmost is true)`)
	p.Accessibility = classify(err, out)
	for _, app := range []string{"Google Chrome", "iTerm", "Terminal"} {
		running, _ := osaOut(ctx, `application "`+app+`" is running`)
		if strings.TrimSpace(running) != "true" {
			continue
		}
		out, err := osaOut(ctx, `tell application "`+app+`" to count windows`)
		p.Automation[app] = classify(err, out)
	}
	writePerms(p)
}

// notePerm records a failure seen while using a permission (a deck shortcut refused, for example).
func notePerm(kind string) {
	if runtime.GOOS != "darwin" {
		return
	}
	p := ReadPerms()
	if p == nil {
		p = &Perms{Automation: map[string]string{}}
	}
	if kind == "accessibility" {
		p.Accessibility = "denied"
	} else {
		p.Automation[kind] = "denied"
	}
	p.At = time.Now().UnixMilli()
	writePerms(*p)
}

func writePerms(p Perms) {
	b, _ := json.MarshalIndent(p, "", "  ")
	_ = os.MkdirAll(stateDir(), 0o700)
	_ = os.WriteFile(PermsPath(), b, 0o600)
}
