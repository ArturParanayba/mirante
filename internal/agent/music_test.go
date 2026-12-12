package agent

import "testing"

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
