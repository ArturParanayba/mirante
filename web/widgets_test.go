package web

import (
	"os"
	"regexp"
	"strconv"
	"testing"

	"github.com/ArturParanayba/mirante/internal/model"
)

// The tablet draws the widgets the server's catalog lists: both lists must have the same types.
func TestWidgetCatalog(t *testing.T) {
	b, err := os.ReadFile("app.js")
	if err != nil {
		t.Fatal(err)
	}
	block := regexp.MustCompile(`(?s)const WIDGETS = \{(.*?)\n\};`).FindSubmatch(b)
	if block == nil {
		t.Fatal("WIDGETS não encontrado em app.js")
	}
	js := map[string]bool{}
	for _, m := range regexp.MustCompile(`(?m)^  '?([a-z-]+)'?: \{ name:`).FindAllSubmatch(block[1], -1) {
		js[string(m[1])] = true
	}
	for _, w := range model.WidgetTypes {
		if !js[w.Type] {
			t.Errorf("%s está no catálogo do servidor e não no tablet", w.Type)
		}
		delete(js, w.Type)
	}
	for k := range js {
		t.Errorf("%s está no tablet e não no catálogo do servidor", k)
	}
}

// TestMaxPages keeps the page limit of the tablet and of the setup page equal to the server's.
func TestMaxPages(t *testing.T) {
	for _, f := range []string{"app.js", "../internal/setup/ui/setup.js"} {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		m := regexp.MustCompile(`MAX_PAGES = (\d+)`).FindSubmatch(b)
		if m == nil || string(m[1]) != strconv.Itoa(model.MaxPages) {
			t.Errorf("%s: MAX_PAGES diferente de %d", f, model.MaxPages)
		}
	}
}

// TestBuild: the page fingerprint the tablets compare must exist, or they never reload after an update.
func TestBuild(t *testing.T) {
	if !regexp.MustCompile(`^[0-9a-f]{12}$`).MatchString(Build) {
		t.Fatalf("impressão digital da página inválida: %q", Build)
	}
}
