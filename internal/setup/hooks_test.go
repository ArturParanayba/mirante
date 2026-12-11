package setup

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHookInstallKeepsOrderAndRemoves(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	p := filepath.Join(dir, ".claude", "settings.json")
	os.MkdirAll(filepath.Dir(p), 0o700)
	orig := "{\n  \"model\": \"opus\",\n  \"hooks\": {\n    \"Stop\": [\n      {\n        \"hooks\": [\n          {\n            \"type\": \"command\",\n            \"command\": \"echo <fim> & ok\"\n          }\n        ]\n      }\n    ]\n  },\n  \"theme\": \"dark\"\n}\n"
	os.WriteFile(p, []byte(orig), 0o600)
	if err := HookApply("claude", true); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(p)
	s := string(b)
	if !strings.Contains(s, `"PermissionRequest"`) || !strings.Contains(s, " hook claude") || !strings.Contains(s, "echo <fim> & ok") {
		t.Fatalf("instalação errada:\n%s", s)
	}
	if strings.Index(s, `"model"`) > strings.Index(s, `"theme"`) {
		t.Fatal("ordem das chaves mudou")
	}
	if st := HookStates()[0]; !st.Installed || !st.Current {
		t.Fatalf("estado: %+v", st)
	}
	// installing twice changes nothing
	d, _, _ := HookPreview("claude", true)
	for _, l := range d {
		if l.Op == "+" || l.Op == "-" {
			t.Fatalf("segunda instalação mudaria: %+v", l)
		}
	}
	if err := HookApply("claude", false); err != nil {
		t.Fatal(err)
	}
	b, _ = os.ReadFile(p)
	if string(b) != orig {
		t.Fatalf("remoção não voltou ao original:\n%s", b)
	}
}

func TestHookCopilotNewFile(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	if err := HookApply("copilot", true); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(filepath.Join(dir, ".copilot", "hooks", "mirante.json"))
	s := string(b)
	if !strings.HasPrefix(s, "{\n  \"version\": 1,") || !strings.Contains(s, `"agentStop"`) || !strings.Contains(s, `"bash"`) {
		t.Fatalf("arquivo do Copilot:\n%s", s)
	}
}

func TestDiff(t *testing.T) {
	d := diff("a\nb\nc", "a\nx\nc")
	var ops string
	for _, l := range d {
		ops += l.Op
	}
	if ops != " -+ " && ops != " +- " {
		t.Fatalf("diff: %q", ops)
	}
}
