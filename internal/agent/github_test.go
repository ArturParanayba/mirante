package agent

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/ArturParanayba/mirante/internal/model"
)

func TestHTMLURL(t *testing.T) {
	cases := map[[2]string]string{
		{"https://api.github.com/repos/o/r/pulls/12", "https://github.com/o/r"}:   "https://github.com/o/r/pull/12",
		{"https://api.github.com/repos/o/r/issues/3", "https://github.com/o/r"}:   "https://github.com/o/r/issues/3",
		{"https://api.github.com/repos/o/r/releases/9", "https://github.com/o/r"}: "https://github.com/o/r",
		{"", "https://github.com/o/r"}:                                            "https://github.com/o/r",
		{"", "javascript:alert(1)"}:                                               "https://github.com/notifications",
	}
	for in, want := range cases {
		if got := htmlURL(in[0], in[1]); got != want {
			t.Errorf("htmlURL(%q) = %q, quero %q", in[0], got, want)
		}
	}
}

// TestReadGitHubLive reads the real GitHub of the gh signed in here: MIRANTE_GH_LIVE=1 go test -run Live ./internal/agent
func TestReadGitHubLive(t *testing.T) {
	if os.Getenv("MIRANTE_GH_LIVE") == "" {
		t.Skip("só com MIRANTE_GH_LIVE=1")
	}
	g := readGitHub(context.Background())
	if g.Err != "" {
		t.Fatal(g.Err)
	}
	ci := map[string]int{}
	for _, it := range g.Mine {
		ci[it.CI]++
	}
	t.Logf("login ok=%v revisões=%d meus=%d issues=%d notificações=%d (itens %d/%d/%d/%d) ci=%v", g.Login != "", g.ReviewsN, g.MineN, g.IssuesN, g.NotifsN, len(g.Reviews), len(g.Mine), len(g.Issues), len(g.Notifs), ci)
	for _, it := range append(append([]model.GHItem{}, g.Notifs...), g.Mine...) {
		if !strings.HasPrefix(it.URL, "https://github.com/") {
			t.Errorf("endereço fora do GitHub: %q", it.URL)
		}
	}
}
