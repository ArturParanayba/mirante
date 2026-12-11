package setup

// Installing Mirante's hooks in each AI tool. The setup page shows the exact change (a diff) and writes only after
// the person confirms; a copy of the previous file is kept next to it (.mirante-bak).
//
// Claude Code and Codex have a hook that runs only when the tool is about to ask for permission and can answer it:
// those get approvals on the tablet. The other tools only run hooks before every tool call, or their "allow" does not
// skip the prompt, so for them Mirante only follows the sessions (started, working, waiting for you, finished).

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
)

type event struct {
	Name    string
	Matcher string // "" leaves the field out
}

type hookTool struct {
	ID, Name  string
	Approvals bool // the tablet can allow or deny
	File      func() string
	Detect    func() bool // the tool seems installed
	Note      string
	Format    string // claude | copilot | cursor | antigravity
	Events    []event
	Timeout   int // in the tool's unit
}

func home(p ...string) string {
	h, _ := os.UserHomeDir()
	return filepath.Join(append([]string{h}, p...)...)
}

func exists(p string) bool { _, err := os.Stat(p); return err == nil }

var lifecycle = "Só acompanha as sessões (início, trabalhando, esperando você, terminou): esta ferramenta não permite aprovar pelo tablet."

var hookTools = []hookTool{
	{ID: "claude", Name: "Claude Code", Approvals: true, Format: "claude", Timeout: 600,
		File: func() string { return home(".claude", "settings.json") }, Detect: func() bool { return exists(home(".claude")) },
		Events: []event{{"PermissionRequest", "*"}},
		Note:   "Os pedidos de permissão aparecem no tablet. As sessões já são lidas sem gancho."},
	{ID: "codex", Name: "Codex", Approvals: true, Format: "claude", Timeout: 600,
		File: func() string { return home(".codex", "hooks.json") }, Detect: func() bool { return exists(home(".codex")) },
		Events: []event{{"PermissionRequest", "*"}},
		Note:   "Depois de gravar, abra o Codex e aprove o gancho novo em /hooks: o Codex só roda ganchos revisados."},
	{ID: "gemini", Name: "Gemini CLI", Format: "claude", Timeout: 5000,
		File: func() string { return home(".gemini", "settings.json") }, Detect: func() bool { return exists(home(".gemini", "settings.json")) },
		Events: []event{{"SessionStart", "*"}, {"SessionEnd", "*"}, {"BeforeAgent", "*"}, {"AfterAgent", "*"}, {"Notification", "*"}},
		Note:   lifecycle},
	{ID: "copilot", Name: "GitHub Copilot CLI", Format: "copilot", Timeout: 5,
		File: func() string { return home(".copilot", "hooks", "mirante.json") }, Detect: func() bool { return exists(home(".copilot")) },
		Events: []event{{"sessionStart", ""}, {"sessionEnd", ""}, {"userPromptSubmitted", ""}, {"agentStop", ""}, {"notification", ""}},
		Note:   lifecycle},
	{ID: "grok", Name: "Grok Build", Format: "claude", Timeout: 5,
		File: func() string { return home(".grok", "hooks", "mirante.json") }, Detect: func() bool { return exists(home(".grok")) },
		Events: []event{{"SessionStart", ""}, {"SessionEnd", ""}, {"UserPromptSubmit", ""}, {"Stop", ""}, {"StopFailure", ""}, {"StopCancelled", ""}, {"Notification", ""}},
		Note:   lifecycle},
	{ID: "cursor", Name: "Cursor (Agents Window)", Format: "cursor", Timeout: 5,
		File: func() string { return home(".cursor", "hooks.json") }, Detect: func() bool { return exists(home(".cursor")) },
		Events: []event{{"sessionStart", ""}, {"sessionEnd", ""}, {"stop", ""}, {"afterAgentResponse", ""}},
		Note:   lifecycle + " Sem aviso de \"esperando você\": o Cursor não tem esse gancho."},
	{ID: "antigravity", Name: "Antigravity (terminal)", Format: "antigravity", Timeout: 5,
		File: func() string { return home(".gemini", "config", "hooks.json") }, Detect: func() bool { return exists(home(".gemini", "antigravity-cli")) || exists(home(".gemini", "config")) },
		Events: []event{{"SessionStart", ""}, {"PreInvocation", ""}, {"Stop", ""}},
		Note:   lifecycle + " O app do Antigravity (o editor) não tem ganchos."},
}

func findTool(id string) (*hookTool, error) {
	for i := range hookTools {
		if hookTools[i].ID == id {
			return &hookTools[i], nil
		}
	}
	return nil, errors.New("ferramenta desconhecida")
}

func shellQuote(s string) string {
	if !strings.ContainsAny(s, " '\"\\$`!*?[]{}()<>|&;#~") {
		return s
	}
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

func (t *hookTool) command() string { return shellQuote(exePath()) + " hook " + t.ID }

// ours says whether a hook command is Mirante's for this tool.
func (t *hookTool) ours(cmd string) bool {
	cmd = strings.TrimSpace(cmd)
	return cmd == t.command() || (strings.Contains(cmd, "mirante") && strings.HasSuffix(cmd, " hook "+t.ID))
}

func strField(o obj, k string) string { v, _ := o.get(k); s, _ := v.(string); return s }

// HookState is what the page shows for one tool.
type HookState struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Approvals bool   `json:"approvals"`
	Present   bool   `json:"present"` // the tool seems installed
	Installed bool   `json:"installed"`
	Current   bool   `json:"current"` // installed and pointing at this binary
	File      string `json:"file"`
	Note      string `json:"note"`
}

func HookStates() []HookState {
	var out []HookState
	for i := range hookTools {
		t := &hookTools[i]
		st := HookState{ID: t.ID, Name: t.Name, Approvals: t.Approvals, Present: t.Detect(), File: t.File(), Note: t.Note}
		if b, err := os.ReadFile(t.File()); err == nil {
			if v, err := parseJSON(b); err == nil {
				cmds := t.commands(v)
				st.Installed = len(cmds) > 0
				st.Current = st.Installed
				for _, c := range cmds {
					if c != t.command() {
						st.Current = false
					}
				}
			}
		}
		out = append(out, st)
	}
	return out
}

// hooksRoot returns the object that maps event names to hook lists, creating it when asked.
func (t *hookTool) hooksRoot(root obj, create bool) (obj, func(obj) obj) {
	switch t.Format {
	case "antigravity": // {"mirante": {"SessionStart": [...]}}
		v, _ := root.get("mirante")
		o, _ := v.(obj)
		return o, func(n obj) obj {
			if len(n) == 0 {
				root.del("mirante")
			} else {
				root.set("mirante", n)
			}
			return root
		}
	default: // {"hooks": {...}} (copilot and cursor also carry "version": 1)
		v, _ := root.get("hooks")
		o, _ := v.(obj)
		return o, func(n obj) obj {
			if len(n) == 0 && t.Format != "copilot" && t.Format != "cursor" {
				root.del("hooks")
			} else {
				if (t.Format == "copilot" || t.Format == "cursor") && create {
					if _, ok := root.get("version"); !ok {
						root = append(obj{{"version", jsonNumber("1")}}, root...)
					}
				}
				root.set("hooks", n)
			}
			return root
		}
	}
}

// commands lists Mirante's hook commands found in a parsed file.
func (t *hookTool) commands(v any) []string {
	root, _ := v.(obj)
	hr, _ := t.hooksRoot(root, false)
	var out []string
	for _, e := range hr {
		list, _ := e.V.([]any)
		for _, item := range list {
			io, _ := item.(obj)
			for _, c := range entryCommands(io) {
				if t.ours(c) {
					out = append(out, c)
				}
			}
		}
	}
	return out
}

// entryCommands returns the commands of one entry: Claude-style ({"hooks": [{"command"}]}) or flat ({"command"} /
// {"bash"}).
func entryCommands(o obj) []string {
	var out []string
	for _, k := range []string{"command", "bash"} {
		if s := strField(o, k); s != "" {
			out = append(out, s)
		}
	}
	if v, ok := o.get("hooks"); ok {
		list, _ := v.([]any)
		for _, h := range list {
			if ho, ok := h.(obj); ok {
				out = append(out, strField(ho, "command"))
			}
		}
	}
	return out
}

// strip removes Mirante's entries for this tool, dropping lists that become empty.
func (t *hookTool) strip(hr obj) obj {
	out := obj{}
	for _, e := range hr {
		list, _ := e.V.([]any)
		var kept []any
		for _, item := range list {
			io, _ := item.(obj)
			mine := false
			for _, c := range entryCommands(io) {
				if t.ours(c) {
					mine = true
				}
			}
			if !mine {
				kept = append(kept, item)
			}
		}
		if len(kept) > 0 || len(list) == 0 {
			if kept == nil {
				kept = []any{}
			}
			out = append(out, kv{e.K, kept})
		}
	}
	return out
}

func (t *hookTool) entry(ev event) obj {
	cmd := t.command()
	switch t.Format {
	case "copilot":
		return obj{{"type", "command"}, {"bash", cmd}, {"timeoutSec", jsonNumber(itoa(t.Timeout))}}
	case "cursor":
		return obj{{"type", "command"}, {"command", cmd}, {"timeout", jsonNumber(itoa(t.Timeout))}}
	}
	h := obj{{"type", "command"}, {"command", cmd}, {"timeout", jsonNumber(itoa(t.Timeout))}}
	if t.ID == "gemini" {
		h = append(h, kv{"name", "mirante"})
	}
	e := obj{}
	if ev.Matcher != "" {
		e = append(e, kv{"matcher", ev.Matcher})
	}
	return append(e, kv{"hooks", []any{h}})
}

// change returns the file's current text and the text after installing (on) or removing (off) Mirante's hooks.
func (t *hookTool) change(on bool) (before, after string, err error) {
	b, err := os.ReadFile(t.File())
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return "", "", err
	}
	v, err := parseJSON(b)
	if err != nil {
		return "", "", errors.New(t.File() + " não é um JSON válido: corrija antes")
	}
	root, ok := v.(obj)
	if !ok {
		return "", "", errors.New(t.File() + " não é um objeto JSON")
	}
	hr, put := t.hooksRoot(root, on)
	hr = t.strip(hr)
	if on {
		for _, ev := range t.Events {
			cur, _ := hr.get(ev.Name)
			list, _ := cur.([]any)
			hr.set(ev.Name, append(list, t.entry(ev)))
		}
	}
	root = put(hr)
	return string(b), string(writeJSON(root, detectIndent(b))), nil
}

// HookPreview returns the diff of installing (on) or removing Mirante's hooks in a tool.
func HookPreview(id string, on bool) ([]DiffLine, string, error) {
	t, err := findTool(id)
	if err != nil {
		return nil, "", err
	}
	before, after, err := t.change(on)
	if err != nil {
		return nil, "", err
	}
	return diff(before, after), t.File(), nil
}

// HookApply writes the change, keeping the previous file as .mirante-bak.
func HookApply(id string, on bool) error {
	t, err := findTool(id)
	if err != nil {
		return err
	}
	before, after, err := t.change(on)
	if err != nil {
		return err
	}
	p := t.File()
	if before == after {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		return err
	}
	mode := os.FileMode(0o600)
	if st, err := os.Stat(p); err == nil {
		mode = st.Mode().Perm()
		if err := os.WriteFile(p+".mirante-bak", []byte(before), mode); err != nil {
			return err
		}
	}
	tmp := p + ".mirante-tmp"
	if err := os.WriteFile(tmp, []byte(after), mode); err != nil {
		return err
	}
	return os.Rename(tmp, p)
}
