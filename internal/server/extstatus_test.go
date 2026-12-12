package server

import (
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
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

func TestRemoveDevice(t *testing.T) {
	t.Setenv("MIRANTE_STATE", t.TempDir())
	s := loadStored()
	s.Devices = []Device{{Name: "a", TokenSHA256: hashToken("tok-a")}, {Name: "b", TokenSHA256: hashToken("tok-b")}}
	if err := s.save(); err != nil {
		t.Fatal(err)
	}
	h := &Hub{stored: loadStored(), subs: map[chan []byte]struct{}{}, dirty: make(chan struct{}, 1)}
	if err := RemoveDevice(deviceID(hashToken("tok-a"))); err != nil {
		t.Fatal(err)
	}
	h.applyRevokes()
	if h.hasDevice(hashToken("tok-a")) || !h.hasDevice(hashToken("tok-b")) {
		t.Fatal("o servidor não tirou só o tablet a")
	}
	if len(loadStored().Devices) != 1 {
		t.Fatal("o arquivo continua com o tablet a")
	}
	if RemoveDevice("../../etc") == nil || RemoveDevice(deviceID(hashToken("tok-a"))) == nil {
		t.Fatal("deveria recusar id inválido ou já removido")
	}
}

func TestFromInternet(t *testing.T) {
	mk := func(remote, hdr string) *http.Request {
		r := httptest.NewRequest("GET", "/api/state", nil)
		r.RemoteAddr = remote
		if hdr != "" {
			r.Header.Set("Tailscale-Funnel-Request", hdr)
		}
		return r
	}
	if !fromInternet(mk("127.0.0.1:5000", "?1")) {
		t.Error("pedido do Funnel não reconhecido")
	}
	if fromInternet(mk("127.0.0.1:5000", "")) {
		t.Error("pedido do Tailscale tratado como internet")
	}
	if fromInternet(mk("192.168.0.10:5000", "?1")) {
		t.Error("cabeçalho vindo de fora do tailscaled não pode valer")
	}
}

func TestSetFav(t *testing.T) {
	f := setFav(nil, "mac:iterm", true)
	f = setFav(f, "linux:ssh", true)
	f = setFav(f, "mac:iterm", true)
	if !reflect.DeepEqual(f, []string{"linux:ssh", "mac:iterm"}) {
		t.Fatalf("repetiu ou perdeu a ordem: %v", f)
	}
	if f = setFav(f, "linux:ssh", false); !reflect.DeepEqual(f, []string{"mac:iterm"}) {
		t.Fatalf("não tirou: %v", f)
	}
	for _, bad := range []string{"", "semdoispontos", "a:b c", "../x:y", "a:" + strings.Repeat("x", 65)} {
		if favID.MatchString(bad) {
			t.Errorf("aceitou %q", bad)
		}
	}
}
