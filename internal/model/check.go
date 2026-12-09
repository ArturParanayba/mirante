package model

import (
	"net/url"
	"regexp"
	"strings"
)

// The checks below guard the only things the iPad may ask a computer to do on its own: open an app,
// open a web address or press a keyboard shortcut. Both the server and the agent run them.

var appName = regexp.MustCompile(`^[\p{L}\p{N} ._&+()'-]{1,60}$`)

// ValidApp accepts a plain application name ("Google Chrome"), never a path or an option.
func ValidApp(name string) bool {
	return appName.MatchString(name) && !strings.HasPrefix(name, "-") && !strings.HasPrefix(name, ".") &&
		!strings.Contains(name, "..")
}

// ValidURL accepts only http and https addresses with a host.
func ValidURL(s string) bool {
	if len(s) > 2000 || strings.ContainsAny(s, " \t\r\n") {
		return false
	}
	u, err := url.Parse(s)
	return err == nil && (u.Scheme == "https" || u.Scheme == "http") && u.Host != "" && u.User == nil
}

// Keys is a parsed keyboard shortcut: modifiers plus one key.
type Keys struct {
	Mods []string // command, control, option, shift
	Key  string   // one letter or digit, or a named key (f1…f12, space, return, escape, tab, left, right, up, down)
}

var keyAlias = map[string]string{
	"cmd": "command", "⌘": "command", "command": "command",
	"ctrl": "control", "⌃": "control", "control": "control",
	"alt": "option", "opt": "option", "⌥": "option", "option": "option",
	"shift": "shift", "⇧": "shift",
}

var namedKey = regexp.MustCompile(`^(f([1-9]|1[0-2])|space|return|enter|escape|esc|tab|left|right|up|down|delete)$`)

// ParseKeys reads "cmd+shift+4", "⌘ ⇧ 4" or "ctrl cmd q". It needs at least one modifier unless the key is f1…f12.
func ParseKeys(s string) (Keys, bool) {
	s = strings.ToLower(strings.TrimSpace(s))
	if s == "" || len(s) > 40 {
		return Keys{}, false
	}
	parts := strings.FieldsFunc(s, func(r rune) bool { return r == '+' || r == ' ' || r == '-' })
	var k Keys
	seen := map[string]bool{}
	for i, p := range parts {
		if m, ok := keyAlias[p]; ok && i < len(parts)-1 {
			if !seen[m] {
				k.Mods = append(k.Mods, m)
				seen[m] = true
			}
			continue
		}
		if i != len(parts)-1 {
			return Keys{}, false
		}
		if len([]rune(p)) == 1 && regexp.MustCompile(`^[a-z0-9]$`).MatchString(p) {
			k.Key = p
		} else if namedKey.MatchString(p) {
			k.Key = p
		} else {
			return Keys{}, false
		}
	}
	if k.Key == "" || (len(k.Mods) == 0 && !strings.HasPrefix(k.Key, "f")) {
		return Keys{}, false
	}
	return k, true
}

// MeetingURL accepts only Google Meet, Zoom and Teams meeting addresses.
var meetingURL = regexp.MustCompile(`^https://(meet\.google\.com/[a-z]{3}-[a-z]{4}-[a-z]{3}|([a-z0-9-]+\.)?zoom\.us/(j|my|w)/[A-Za-z0-9.?=&_-]+|teams\.microsoft\.com/l/meetup-join/\S+)$`)

func ValidMeetingURL(s string) bool { return len(s) < 1500 && meetingURL.MatchString(s) }
