package agent

import "testing"

func TestRecentExit(t *testing.T) {
	cases := map[string]bool{
		"Exited (1) 5 minutes ago":          true,
		"Exited (137) About an hour ago":    true,
		"Exited (2) 23 hours ago":           true,
		"Exited (0) 3 minutes ago":          true, // matched here, dropped later because the code is 0
		"Exited (255) 6 weeks ago":          false,
		"Exited (1) 2 days ago":             false,
		"Up 4 hours (healthy)":              false,
		"Exited (1) Less than a second ago": true,
	}
	for s, want := range cases {
		if got := recentExit.MatchString(s); got != want {
			t.Errorf("%q: %v, quero %v", s, got, want)
		}
	}
}
