package server

import (
	"reflect"
	"testing"

	"github.com/ArturParanayba/mirante/internal/model"
)

func TestWantedStatus(t *testing.T) {
	l := model.Layout{Pages: []model.Page{{Kind: "cols", Cols: []model.Column{{Items: []model.Widget{
		{Type: "status", Cfg: map[string]string{"providers": "GitHub, vercel, https://evil.example, github"}},
		{Type: "clock"},
	}}}}}}
	if got := wantedStatus(l); !reflect.DeepEqual(got, []string{"github", "vercel"}) {
		t.Errorf("com ajuste: %v", got)
	}
	l.Pages[0].Cols[0].Items[0].Cfg = nil
	if got := wantedStatus(l); !reflect.DeepEqual(got, defaultStatus) {
		t.Errorf("sem ajuste: %v", got)
	}
	l.Pages[0].Cols[0].Items = l.Pages[0].Cols[0].Items[1:]
	if got := wantedStatus(l); len(got) != 0 {
		t.Errorf("sem widget não deveria ler nada: %v", got)
	}
}
