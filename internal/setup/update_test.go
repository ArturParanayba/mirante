package setup

import "testing"

func TestCompareVer(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"v0.1.0", "v0.2.0", -1},
		{"v0.2.0", "v0.2.0", 0},
		{"v0.2.0-3-gabc1234", "v0.2.0", 1},
		{"v0.1.0-7-gc9d14fb", "v0.2.0", -1},
		{"v1.0.0", "v0.9.9", 1},
		{"v0.10.0", "v0.9.0", 1},
	}
	for _, c := range cases {
		a, ok1 := parseVer(c.a)
		b, ok2 := parseVer(c.b)
		if !ok1 || !ok2 || compareVer(a, b) != c.want {
			t.Errorf("%s × %s: quero %d", c.a, c.b, c.want)
		}
	}
	for _, bad := range []string{"dev", "v1.2", "1.2.3", "v1.2.3-beta"} {
		if _, ok := parseVer(bad); ok {
			t.Errorf("%q não deveria ser versão", bad)
		}
	}
}
