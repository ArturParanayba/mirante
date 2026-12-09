package agent

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/ArturParanayba/mirante/internal/model"
	"golang.org/x/sys/unix"
)

// meetingWatch finds a Google Meet call in a Chrome tab or a Zoom meeting, and presses their buttons.
// Reading the Meet microphone needs Chrome's "Allow JavaScript from Apple Events" (View → Developer); without it the
// state is unknown and the keyboard shortcuts are used. Zoom needs the Accessibility permission.
type meetingWatch struct {
	cur     *model.Meeting
	key     string
	sysIn   bool
	savedIn int
	readAt  time.Time
	cached  *model.Meeting
	lastErr string
}

const meetJS = `(function(){var q=function(s){return document.querySelector(s)};` +
	`var m=q('[data-is-muted][aria-label*="icrophone" i],[data-is-muted][aria-label*="icrofone" i]');` +
	`var c=q('[data-is-muted][aria-label*="amera" i],[data-is-muted][aria-label*="âmera" i]');` +
	`var l=q('[aria-label*="Leave call" i],[aria-label*="Sair da chamada" i]');` +
	`return (m?m.getAttribute('data-is-muted'):'?')+','+(c?c.getAttribute('data-is-muted'):'?')+','+(l?'in':'out')})()`

func asText(s string) string { return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(s) + `"` }

// meetingAppsRunning reads the process table directly (no child process).
func meetingAppsRunning() bool {
	procs, err := unix.SysctlKinfoProcSlice("kern.proc.all")
	if err != nil {
		return true
	}
	for i := range procs {
		c := procs[i].Proc.P_comm[:]
		n := 0
		for n < len(c) && c[n] != 0 {
			n++
		}
		switch string(c[:n]) {
		case "Google Chrome", "zoom.us":
			return true
		}
	}
	return false
}

// findMeet returns window index, tab index, URL and title of the first Meet call tab.
const findMeet = `if application "Google Chrome" is running then
	tell application "Google Chrome"
		set wi to 0
		repeat with w in windows
			set wi to wi + 1
			set ti to 0
			repeat with t in tabs of w
				set ti to ti + 1
				set u to URL of t
				if u starts with "https://meet.google.com/" and (count of u) ≥ 36 then
					set js to "?,?,?"
					try
						set js to execute t javascript %s
					end try
					return (wi as text) & "	" & (ti as text) & "	" & u & "	" & (title of t) & "	" & js
				end if
			end repeat
		end repeat
	end tell
end if
if application "zoom.us" is running then
	tell application "System Events" to tell process "zoom.us"
		set inCall to false
		repeat with nm in {"Meeting", "Reunião"}
			if exists menu bar item nm of menu bar 1 then
				set inCall to true
				set mic to "?"
				if exists menu item "Mute audio" of menu 1 of menu bar item nm of menu bar 1 then set mic to "false"
				if exists menu item "Unmute audio" of menu 1 of menu bar item nm of menu bar 1 then set mic to "true"
				return "zoom	0	" & "	" & "Zoom	" & mic & ",?,in"
			end if
		end repeat
	end tell
end if
return ""`

func (m *meetingWatch) read(ctx context.Context) *model.Meeting {
	if time.Since(m.readAt) < 4*time.Second {
		return m.cached
	}
	m.readAt = time.Now()
	if !meetingAppsRunning() { // no Chrome and no Zoom: nothing to ask, and no osascript started
		m.cur, m.key, m.cached = nil, "", nil
		return nil
	}
	out, err := osaOut(ctx, fmt.Sprintf(findMeet, asText(meetJS)))
	if err != nil && err.Error() != m.lastErr { // log each new failure once (a missing permission shows up here)
		log.Printf("reunião: %v", err)
	}
	m.lastErr = ""
	if err != nil {
		m.lastErr = err.Error()
	}
	f := strings.Split(out, "\t")
	if err != nil || len(f) < 5 {
		m.cur, m.key, m.cached = nil, "", nil
		return nil
	}
	st := strings.Split(f[4], ",")
	for len(st) < 3 {
		st = append(st, "?")
	}
	app, title, u := "Google Meet", strings.TrimPrefix(f[3], "Meet - "), f[2]
	if f[0] == "zoom" {
		app, title, u = "Zoom", "Reunião no Zoom", ""
	} else if st[2] == "out" {
		// a Meet page that is not in the call (the lobby or the "you left" screen)
		m.cur, m.key, m.cached = nil, "", nil
		return nil
	}
	if i := strings.Index(u, "?"); i > 0 {
		u = u[:i]
	}
	key := app + u
	if m.key != key {
		m.key = key
		m.cur = &model.Meeting{App: app, Title: title, URL: u, Since: time.Now().UnixMilli()}
	}
	b := func(s string) *bool {
		if s == "?" {
			return nil
		}
		v := s != "true" // data-is-muted="true" means off
		return &v
	}
	m.cur.Mic, m.cur.Cam, m.cur.SysIn = b(st[0]), b(st[1]), m.sysIn
	cp := *m.cur
	m.cached = &cp
	return m.cached
}

func (m *meetingWatch) act(ctx context.Context, a string) (string, error) {
	if a == "sysmute" {
		return m.toggleInput(ctx)
	}
	cur := m.read(ctx)
	if cur == nil {
		return "", errors.New("nenhuma reunião aberta")
	}
	m.readAt = time.Time{} // read the new state on the next report
	if cur.App == "Zoom" {
		keys := map[string]string{"mic": `keystroke "a" using {command down, shift down}`, "cam": `keystroke "v" using {command down, shift down}`,
			"hand": `keystroke "y" using {option down}`, "leave": `keystroke "w" using {command down}`}[a]
		if keys == "" {
			return "", errors.New("ação desconhecida")
		}
		return label(a), osa(ctx, `tell application "zoom.us" to activate
delay 0.2
tell application "System Events" to `+keys)
	}
	click := map[string]string{
		"mic":   `[data-is-muted][aria-label*="icrophone" i],[data-is-muted][aria-label*="icrofone" i]`,
		"cam":   `[data-is-muted][aria-label*="amera" i],[data-is-muted][aria-label*="âmera" i]`,
		"hand":  `[aria-label*="aise hand" i],[aria-label*="ower hand" i],[aria-label*="evantar a mão" i],[aria-label*="baixar a mão" i]`,
		"leave": `[aria-label*="Leave call" i],[aria-label*="Sair da chamada" i]`,
	}[a]
	if click == "" {
		return "", errors.New("ação desconhecida")
	}
	js := `(function(){var b=document.querySelector(` + "'" + click + "'" + `);if(!b)return 'no';b.click();return 'ok'})()`
	shortcut := map[string]string{"mic": `keystroke "d" using {command down}`, "cam": `keystroke "e" using {command down}`,
		"hand": `keystroke "h" using {control down, command down}`, "leave": ""}[a]
	script := fmt.Sprintf(`tell application "Google Chrome"
	repeat with w in windows
		repeat with t in tabs of w
			if (URL of t) starts with %s then
				try
					if (execute t javascript %s) is "ok" then return "ok"
				end try
				if %s is "" then
					close t
					return "ok"
				end if
				set index of w to 1
				set active tab index of w to (my tabIndex(w, t))
				activate
				delay 0.2
				tell application "System Events" to %s
				return "ok"
			end if
		end repeat
	end repeat
end tell
return "none"
on tabIndex(w, t)
	tell application "Google Chrome"
		set i to 0
		repeat with x in tabs of w
			set i to i + 1
			if id of x is id of t then return i
		end repeat
	end tell
	return 1
end tabIndex`, asText(cur.URL), asText(js), asText(shortcut), orNoop(shortcut))
	out, err := osaOut(ctx, script)
	if err != nil {
		return "", errors.New("o Chrome não respondeu (permita a automação do Chrome para o Mirante)")
	}
	if out != "ok" {
		return "", errors.New("a aba do Meet não foi encontrada")
	}
	return label(a), nil
}

func orNoop(s string) string {
	if s == "" {
		return `key code 63` // fn: never reached, the tab is closed before
	}
	return s
}

func label(a string) string {
	return map[string]string{"mic": "Microfone alternado", "cam": "Câmera alternada", "hand": "Mão alternada", "leave": "Saindo da reunião"}[a]
}

// toggleInput zeroes the Mac's input volume (every app) and puts it back.
func (m *meetingWatch) toggleInput(ctx context.Context) (string, error) {
	if !m.sysIn {
		out, err := osaOut(ctx, `input volume of (get volume settings)`)
		if err != nil {
			return "", err
		}
		fmt.Sscan(out, &m.savedIn)
		if m.savedIn <= 0 {
			m.savedIn = 75
		}
		if err := osa(ctx, `set volume input volume 0`); err != nil {
			return "", err
		}
		m.sysIn = true
		return "Entrada de som do Mac zerada", nil
	}
	if err := osa(ctx, fmt.Sprintf(`set volume input volume %d`, m.savedIn)); err != nil {
		return "", err
	}
	m.sysIn = false
	return "Entrada de som do Mac restaurada", nil
}
