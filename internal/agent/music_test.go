package agent

import (
	"errors"
	"strings"
	"testing"
)

func TestParseNowPlaying(t *testing.T) {
	m := parseNowPlaying("Spotify", "playing\tMúsica de teste\tBanda\tÁlbum\thttps://i.scdn.co/image/abc\t12,5\t200")
	if m == nil || m.State != "playing" || m.Pos != 12.5 || m.Dur != 200 || m.Art == "" || m.Track != "Música de teste" {
		t.Fatalf("leitura errada: %+v", m)
	}
	if m := parseNowPlaying("Spotify", "paused\tX\tY\tZ\thttps://evil.example/x.png\t1\t2"); m == nil || m.Art != "" || m.State != "paused" {
		t.Fatalf("capa de fora deveria ser ignorada: %+v", m)
	}
	if parseNowPlaying("Música", "") != nil {
		t.Fatal("vazio deveria ser nada tocando")
	}
}

func TestStuckApp(t *testing.T) {
	err := stuckApp("Spotify", errors.New("_LSOpenURLsWithCompletionHandler() failed for the application /Applications/Spotify.app with error -1712."))
	if err == nil || !strings.Contains(err.Error(), "não responde") || !strings.Contains(err.Error(), "Spotify") {
		t.Fatalf("mensagem ruim: %v", err)
	}
	if stuckApp("Spotify", nil) != nil {
		t.Fatal("sem erro deveria continuar sem erro")
	}
	if e := errors.New("outro"); stuckApp("Spotify", e) != e {
		t.Fatal("outros erros passam como estão")
	}
}
