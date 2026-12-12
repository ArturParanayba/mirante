package server

import (
	"bufio"
	"context"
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
	"time"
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
	Weather            *WeatherCfg   `json:"weather,omitempty"`
	Checks             []CheckCfg    `json:"checks,omitempty"`
	Mode               string        `json:"mode,omitempty"`             // tailscale | lan (see Network)
	PublicURL          string        `json:"publicUrl,omitempty"`        // the address tablets and computers use
	TLS                bool          `json:"tls,omitempty"`              // lan mode: serve HTTPS with the local certificate authority
	InternetReadOnly   bool          `json:"internetReadOnly,omitempty"` // through Tailscale Funnel tablets only look: no approvals, no commands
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
	tok, err := NewAgent(id, name)
	if err != nil {
		return err
	}
	fmt.Printf("Computador %q registrado. Token (aparece só agora; coloque no agent.json desse computador):\n%s\n", id, tok)
	return nil
}

// AddCalendar asks for the calendar's secret iCal address on standard input, so it never goes on the command line
// (and from there into the shell history or the process list).
func AddCalendar(name, color string) error {
	if _, err := LoadConfig(); err != nil {
		return err
	}
	fmt.Fprint(os.Stderr, "Cole o endereço secreto no formato iCal e tecle Enter: ")
	line, err := bufio.NewReader(os.Stdin).ReadString('\n')
	if err != nil && line == "" {
		return errors.New("nenhum endereço lido")
	}
	if err := PutCalendar(name, color, line); err != nil {
		return err
	}
	fmt.Printf("Agenda %q salva. Reinicie o servidor para carregar: systemctl --user restart mirante-server\n", name)
	return nil
}

// RemoveCalendar drops a calendar by name.
func RemoveCalendar(name string) error {
	if err := DeleteCalendar(name); err != nil {
		return err
	}
	fmt.Printf("Agenda %q removida. Reinicie o servidor: systemctl --user restart mirante-server\n", name)
	return nil
}

// ListCalendars shows names and colors, never the addresses.
func ListCalendars() error {
	c, err := LoadConfig()
	if err != nil {
		return err
	}
	if len(c.Calendars) == 0 {
		fmt.Println("Nenhuma agenda configurada.")
	}
	for _, k := range c.Calendars {
		fmt.Printf("%s  %s\n", k.Color, k.Name)
	}
	return nil
}

// SetTrelloKey asks for the Trello API key and token on standard input, so they never go on the command line.
func SetTrelloKey() error {
	if _, err := LoadConfig(); err != nil {
		return err
	}
	in := bufio.NewReader(os.Stdin)
	ask := func(q string) string {
		fmt.Fprint(os.Stderr, q)
		s, _ := in.ReadString('\n')
		return strings.TrimSpace(s)
	}
	key := ask("Cole a chave da API (API key) e tecle Enter: ")
	tok := ask("Cole o token e tecle Enter: ")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := PutTrelloKey(ctx, key, tok); err != nil {
		return err
	}
	fmt.Println("Chave e token do Trello salvos. Reinicie o servidor: systemctl --user restart mirante-server")
	return nil
}
