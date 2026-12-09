package server

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base32"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Config is ~/.config/mirante/server.json. It holds secrets (agent token hashes, calendar addresses, the Trello
// token), so it is written with mode 0600 and must never be committed.
type Config struct {
	Listen             string        `json:"listen"`
	SecureCookie       bool          `json:"secureCookie"`
	ApprovalTimeoutSec int           `json:"approvalTimeoutSec"`
	LinksMachine       string        `json:"linksMachine"`
	Agents             []AgentCfg    `json:"agents"`
	Calendars          []CalendarCfg `json:"calendars"`
	Trello             *TrelloCfg    `json:"trello,omitempty"`
}

type AgentCfg struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	TokenSHA256 string `json:"tokenSha256"`
}

type CalendarCfg struct {
	Name  string `json:"name"`
	Color string `json:"color"`
	URL   string `json:"url"` // the calendar's secret iCal address: a password, keep it private
}

type TrelloCfg struct {
	Key     string   `json:"key"`
	Token   string   `json:"token"`
	Board   string   `json:"board"`             // board id or short link (the part after /b/)
	Title   string   `json:"title,omitempty"`   // page title; the board name when empty
	Columns []string `json:"columns,omitempty"` // the three fixed columns; the first three lists when empty
	Extra   []string `json:"extra,omitempty"`   // choices for the fourth column; every other list when empty
	MoveTo  []string `json:"moveTo,omitempty"`  // lists a card can be moved to; all when empty
	Filters []string `json:"filters,omitempty"` // label filters; every label in use when empty
	Hide    []string `json:"hide,omitempty"`    // lists never shown
	Done    string   `json:"done,omitempty"`    // the list of finished cards, left out of counts ("Feito" when empty)
}

func ConfigDir() string {
	if d := os.Getenv("MIRANTE_CONFIG"); d != "" {
		return d
	}
	h, _ := os.UserHomeDir()
	return filepath.Join(h, ".config", "mirante")
}

func StateDir() string {
	if d := os.Getenv("MIRANTE_STATE"); d != "" {
		return d
	}
	h, _ := os.UserHomeDir()
	return filepath.Join(h, ".local", "state", "mirante")
}

func configPath() string { return filepath.Join(ConfigDir(), "server.json") }

func LoadConfig() (*Config, error) {
	b, err := os.ReadFile(configPath())
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("%s não existe: rode `mirante server init`", configPath())
		}
		return nil, err
	}
	if err := checkPrivate(configPath()); err != nil {
		return nil, err
	}
	c := &Config{}
	if err := json.Unmarshal(b, c); err != nil {
		return nil, fmt.Errorf("%s: %w", configPath(), err)
	}
	if c.Listen == "" {
		c.Listen = "127.0.0.1:8787"
	}
	if c.ApprovalTimeoutSec <= 0 || c.ApprovalTimeoutSec > 3600 {
		c.ApprovalTimeoutSec = 540
	}
	for i, cal := range c.Calendars {
		if cal.Color == "" {
			c.Calendars[i].Color = []string{"#4ade80", "#60a5fa", "#f472b6", "#f5b83d", "#a78bfa"}[i%5]
		}
	}
	return c, nil
}

func SaveConfig(c *Config) error { return writePrivate(configPath(), c) }

// checkPrivate refuses a secrets file others can read.
func checkPrivate(p string) error {
	st, err := os.Stat(p)
	if err != nil {
		return err
	}
	if st.Mode().Perm()&0o077 != 0 {
		return fmt.Errorf("%s pode ser lido por outros usuários: rode `chmod 600 %s`", p, p)
	}
	return nil
}

func writePrivate(p string, v any) error {
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		return err
	}
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(p), ".tmp-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return err
	}
	if _, err := tmp.Write(append(b, '\n')); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), p)
}

func randToken(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return strings.ToLower(strings.TrimRight(base32.StdEncoding.EncodeToString(b), "="))
}

func hashToken(t string) string {
	s := sha256.Sum256([]byte(t))
	return hex.EncodeToString(s[:])
}

// Init writes a new server.json if there is none.
func Init() error {
	if _, err := os.Stat(configPath()); err == nil {
		return fmt.Errorf("%s já existe", configPath())
	}
	c := &Config{Listen: "127.0.0.1:8787", SecureCookie: true, ApprovalTimeoutSec: 540, Agents: []AgentCfg{}, Calendars: []CalendarCfg{}}
	if err := SaveConfig(c); err != nil {
		return err
	}
	fmt.Println("Criado", configPath())
	return nil
}

// AddAgent registers a computer and prints its token once. Only the token's hash is stored.
func AddAgent(id, name string) error {
	c, err := LoadConfig()
	if err != nil {
		return err
	}
	if id == "" || strings.ContainsAny(id, " /") {
		return errors.New("id inválido")
	}
	tok := "mir_" + randToken(32)
	found := false
	for i := range c.Agents {
		if c.Agents[i].ID == id {
			c.Agents[i].TokenSHA256, c.Agents[i].Name, found = hashToken(tok), name, true
		}
	}
	if !found {
		c.Agents = append(c.Agents, AgentCfg{ID: id, Name: name, TokenSHA256: hashToken(tok)})
	}
	if err := SaveConfig(c); err != nil {
		return err
	}
	fmt.Printf("Computador %q registrado. Token (aparece só agora; coloque no agent.json desse computador):\n%s\n", id, tok)
	return nil
}
