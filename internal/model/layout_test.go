package model

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func TestTemplatesValid(t *testing.T) {
	for _, tp := range Templates() {
		l := CloneLayout(tp.Layout)
		if err := l.Normalize(); err != nil {
			t.Errorf("%s: %v", tp.ID, err)
		}
	}
}

func TestNormalize(t *testing.T) {
	bad := []string{
		`{"pages":[]}`,
		`{"pages":[{"id":"a","kind":"cols","cols":[]}]}`,
		`{"pages":[{"id":"a","kind":"cols","cols":[{"items":[{"type":"rm -rf"}]}]}]}`,
		`{"pages":[{"id":"a","kind":"cols","cols":[{"items":[{"type":"clock"},{"type":"clock"}]}]}]}`,
		`{"pages":[{"id":"a","kind":"deck"},{"id":"b","kind":"deck"}]}`,
		`{"pages":[{"id":"a","kind":"script"}]}`,
		`{"pages":[{"id":"A B","kind":"deck"}]}`,
		`{"pages":[{"id":"a","kind":"deck"}]}`, // no column page for the approvals
		`{"pages":[{"id":"a","kind":"cols","cols":[{"items":[{"type":"clock","cfg":{"x y":"1"}}]}]}]}`,
		`{"pages":[{"id":"a","kind":"cols","cols":[{"items":[{"type":"clock","cfg":{"cmd":"1"}}]}]}]}`,
		`{"pages":[{"id":"a","kind":"cols","cols":[{"items":[{"type":"value"}]}]}]}`,
	}
	for _, s := range bad {
		var l Layout
		if err := json.Unmarshal([]byte(s), &l); err != nil {
			t.Fatal(err)
		}
		if l.Normalize() == nil {
			t.Errorf("aceitou: %s", s)
		}
	}
	var l Layout
	_ = json.Unmarshal([]byte(`{"pages":[{"id":"x","kind":"cols","cols":[{"w":9,"items":[{"type":"agenda","size":"gigante"},{"type":"clock","size":"l"}]}]}]}`), &l)
	if err := l.Normalize(); err != nil {
		t.Fatal(err)
	}
	c := l.Pages[0].Cols[0]
	if c.W != 1.6 || len(c.Items) != 3 || c.Items[0].Type != "approvals" || c.Items[1].Size != "l" || c.Items[2].Size != "m" {
		t.Errorf("normalizou errado: %+v", c)
	}
	for _, it := range c.Items {
		if it.ID == "" || strings.ContainsAny(it.ID, " /") {
			t.Errorf("id: %q", it.ID)
		}
	}
	if l.Pages[0].Name != "Colunas" {
		t.Errorf("nome padrão: %q", l.Pages[0].Name)
	}
}

func TestValueRepeats(t *testing.T) {
	var l Layout
	_ = json.Unmarshal([]byte(`{"pages":[{"id":"a","kind":"cols","cols":[{"items":[{"type":"value","cfg":{"key":"vendas"}},{"type":"value","cfg":{"key":"erros","unit":"%"}},{"type":"gh-prs","cfg":{"repos":"o/*"}}]}]}]}`), &l)
	if err := l.Normalize(); err != nil {
		t.Fatal(err)
	}
	if ids := l.Pages[0].Cols[0].Items; ids[1].ID == ids[2].ID {
		t.Error("ids repetidos")
	}
}

func TestManyPages(t *testing.T) {
	mk := func(n int) Layout {
		l := DefaultLayout()
		for len(l.Pages) < n {
			l.Pages = append(l.Pages, Page{ID: fmt.Sprintf("x%d", len(l.Pages)), Name: "Extra", Kind: "cols", Cols: []Column{{W: 1, Items: []Widget{{Type: "notes"}}}}})
		}
		return l
	}
	if l := mk(MaxPages); l.Normalize() != nil {
		t.Fatalf("%d páginas deveriam valer", MaxPages)
	}
	if l := mk(MaxPages + 1); l.Normalize() == nil {
		t.Fatalf("%d páginas deveriam ser recusadas", MaxPages+1)
	}
}
