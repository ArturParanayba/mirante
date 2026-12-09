package model

import "testing"

func TestParseKeys(t *testing.T) {
	ok := map[string]string{"cmd+shift+4": "4", "⌘ ⇧ 4": "4", "ctrl cmd q": "q", "f5": "f5", "alt+space": "space"}
	for in, key := range ok {
		k, good := ParseKeys(in)
		if !good || k.Key != key {
			t.Errorf("%q: got %+v %v", in, k, good)
		}
	}
	for _, in := range []string{"", "q", "cmd+", "cmd+shift+ab", "cmd+\"; do shell script", "rm -rf /"} {
		if _, good := ParseKeys(in); good {
			t.Errorf("%q should be refused", in)
		}
	}
}

func TestValidApp(t *testing.T) {
	for _, s := range []string{"Google Chrome", "zoom.us", "Visual Studio Code", "iTerm"} {
		if !ValidApp(s) {
			t.Errorf("%q should be accepted", s)
		}
	}
	for _, s := range []string{"../../bin/sh", "/Applications/x", "-a", "a\"b", "x;y", ""} {
		if ValidApp(s) {
			t.Errorf("%q should be refused", s)
		}
	}
}

func TestValidURL(t *testing.T) {
	if !ValidURL("https://trello.com/c/abc") || ValidURL("file:///etc/passwd") || ValidURL("javascript:alert(1)") || ValidURL("https://u:p@x.com") {
		t.Fatal("url check")
	}
	if !ValidMeetingURL("https://meet.google.com/abc-defg-hij") || ValidMeetingURL("https://evil.com/meet.google.com/abc-defg-hij") {
		t.Fatal("meeting url check")
	}
}
