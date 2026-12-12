package agent

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"

	"github.com/ArturParanayba/mirante/internal/model"
)

func (c *Config) buttons() []model.Button {
	var out []model.Button
	for _, b := range c.Deck {
		d := b.Detail
		if d == "" {
			switch b.Kind {
			case "app":
				d = b.App
			case "url":
				d = b.URL
			case "keys":
				d = b.Keys
			case "media":
				d = b.Media
			case "cmd":
				d = "comando do arquivo de configuração"
			}
		}
		out = append(out, model.Button{ID: b.ID, Tab: b.Tab, Label: b.Label, Icon: b.Icon, Color: b.Color, Kind: b.Kind, Detail: d, Toggle: b.Toggle})
	}
	return out
}

func appDirs() []string {
	h, _ := os.UserHomeDir()
	return []string{"/Applications", "/System/Applications", "/System/Applications/Utilities", filepath.Join(h, "Applications")}
}

// installedApps lists the apps the iPad may offer for a new button.
func installedApps() []string {
	if runtime.GOOS != "darwin" {
		return nil
	}
	seen := map[string]bool{}
	var out []string
	for _, d := range appDirs() {
		ents, _ := os.ReadDir(d)
		for _, e := range ents {
			n, ok := strings.CutSuffix(e.Name(), ".app")
			if ok && !seen[n] && model.ValidApp(n) {
				seen[n] = true
				out = append(out, n)
			}
		}
	}
	sort.Strings(out)
	return out
}

func appInstalled(name string) bool {
	for _, d := range appDirs() {
		if _, err := os.Stat(filepath.Join(d, name+".app")); err == nil {
			return true
		}
	}
	return false
}

func run(ctx context.Context, timeout time.Duration, name string, args ...string) error {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	out, err := exec.CommandContext(ctx, name, args...).CombinedOutput()
	if err != nil {
		msg := strings.TrimSpace(string(out))
		if len(msg) > 160 {
			msg = msg[:160]
		}
		if msg == "" {
			msg = err.Error()
		}
		return errors.New(msg)
	}
	return nil
}

func openApp(ctx context.Context, name string) error {
	if runtime.GOOS != "darwin" {
		return errors.New("abrir app só funciona no Mac")
	}
	return stuckApp(name, run(ctx, 15*time.Second, "/usr/bin/open", "-a", name))
}

// stuckApp turns macOS's "Apple event timed out" (-1712) into what to do: the app is open but frozen, and
// opening it again can't help until it is quit.
func stuckApp(name string, err error) error {
	if err != nil && strings.Contains(err.Error(), "-1712") {
		return fmt.Errorf("o %s está aberto no Mac, mas não responde: feche-o (⌥⌘Esc → Forçar Encerrar) e tente de novo", name)
	}
	return err
}

func openURL(ctx context.Context, u string) error {
	if !model.ValidURL(u) {
		return errors.New("endereço recusado")
	}
	if runtime.GOOS == "darwin" {
		return run(ctx, 15*time.Second, "/usr/bin/open", u)
	}
	return run(ctx, 15*time.Second, "xdg-open", u)
}

var keyCodes = map[string]int{"return": 36, "enter": 76, "tab": 48, "space": 49, "delete": 51, "escape": 53, "esc": 53,
	"left": 123, "right": 124, "down": 125, "up": 126, "f1": 122, "f2": 120, "f3": 99, "f4": 118, "f5": 96, "f6": 97,
	"f7": 98, "f8": 100, "f9": 101, "f10": 109, "f11": 103, "f12": 111}

// pressKeys sends a shortcut through System Events (needs the Accessibility permission). The key and the modifiers
// come from model.ParseKeys, so only letters, digits and named keys reach the script.
func pressKeys(ctx context.Context, s string) error {
	if runtime.GOOS != "darwin" {
		return errors.New("atalhos de teclado só funcionam no Mac")
	}
	k, ok := model.ParseKeys(s)
	if !ok {
		return errors.New("atalho recusado")
	}
	mods := ""
	if len(k.Mods) > 0 {
		parts := make([]string, len(k.Mods))
		for i, m := range k.Mods {
			parts[i] = m + " down"
		}
		mods = " using {" + strings.Join(parts, ", ") + "}"
	}
	act := fmt.Sprintf(`keystroke "%s"%s`, k.Key, mods)
	if code, ok := keyCodes[k.Key]; ok {
		act = fmt.Sprintf(`key code %d%s`, code, mods)
	}
	return osa(ctx, `tell application "System Events" to `+act)
}

func osa(ctx context.Context, script string) error {
	return run(ctx, 10*time.Second, "/usr/bin/osascript", "-e", script)
}

func osaOut(ctx context.Context, script string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	var stderr strings.Builder
	cmd := exec.CommandContext(ctx, "/usr/bin/osascript", "-e", script)
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil && stderr.Len() > 0 {
		err = errors.New(strings.TrimSpace(stderr.String()))
	}
	return strings.TrimSpace(string(out)), err
}

// media actions talk to Spotify or Music, whichever is running; volume and mute act on the Mac itself.
func media(ctx context.Context, a string) error {
	if runtime.GOOS != "darwin" {
		return errors.New("mídia só funciona no Mac")
	}
	switch a {
	case "volup":
		return osa(ctx, `set volume output volume ((output volume of (get volume settings)) + 10)`)
	case "voldown":
		return osa(ctx, `set volume output volume ((output volume of (get volume settings)) - 10)`)
	case "mute":
		return osa(ctx, `set volume output muted (not (output muted of (get volume settings)))`)
	}
	verb := map[string]string{"playpause": "playpause", "next": "next track", "prev": "previous track"}[a]
	if verb == "" {
		return errors.New("ação de mídia desconhecida")
	}
	player := "Spotify"
	if !running("Spotify") {
		player = "Música"
	}
	return stuckApp(player, osa(ctx, fmt.Sprintf(`if application "Spotify" is running then
	tell application "Spotify" to %[1]s
else if application "Music" is running then
	tell application "Music" to %[1]s
else
	error "Nenhum player aberto (Spotify ou Música)"
end if`, verb)))
}

// runButton runs a button from this computer's own config.
func (a *Agent) runButton(ctx context.Context, id string) (string, error) {
	for _, b := range a.cfg.Deck {
		if b.ID != id {
			continue
		}
		switch b.Kind {
		case "app":
			return "Abrindo " + b.Label, openApp(ctx, b.App)
		case "url":
			return "Abrindo " + b.Label, openURL(ctx, b.URL)
		case "keys":
			return "Atalho " + b.Label + " enviado", pressKeys(ctx, b.Keys)
		case "media":
			return b.Label, media(ctx, b.Media)
		case "cmd":
			if len(b.Argv) == 0 {
				return "", errors.New("botão sem comando")
			}
			cmd := exec.Command(b.Argv[0], b.Argv[1:]...)
			cmd.Dir, _ = os.UserHomeDir()
			if err := cmd.Start(); err != nil {
				return "", err
			}
			go func() { _ = cmd.Wait() }()
			return "Executando " + b.Label, nil
		}
		return "", errors.New("tipo de botão desconhecido")
	}
	return "", errors.New("botão não existe mais neste computador")
}

// runCustom runs a button made on the iPad: only apps, addresses and shortcuts, checked again here.
func runCustom(ctx context.Context, kind, value string) (string, error) {
	switch kind {
	case "app":
		if !model.ValidApp(value) || !appInstalled(value) {
			return "", errors.New("app não encontrado")
		}
		return "Abrindo " + value, openApp(ctx, value)
	case "url":
		return "Abrindo o endereço", openURL(ctx, value)
	case "keys":
		return "Atalho enviado", pressKeys(ctx, value)
	}
	return "", errors.New("tipo de botão recusado")
}
