package agent

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"time"
)

// Config is ~/.config/mirante/agent.json (mode 0600: it holds this computer's token).
type Config struct {
	Server             string      `json:"server"`          // https://servidor.sua-rede.ts.net
	Token              string      `json:"token"`           // from `mirante server add-agent`
	Proxy              string      `json:"proxy,omitempty"` // socks5://localhost:1055 when Tailscale runs in userspace mode
	Disks              []DiskCfg   `json:"disks,omitempty"` // disks to show; "/" when empty
	ClaudeLimits       *bool       `json:"claudeLimits,omitempty"`
	CodexLimits        *bool       `json:"codexLimits,omitempty"`
	ApprovalTimeoutSec int         `json:"approvalTimeoutSec,omitempty"`
	Deck               []ButtonCfg `json:"deck,omitempty"`
	Docker             *bool       `json:"docker,omitempty"` // report containers; on when Docker is installed
	CI                 []string    `json:"ci,omitempty"`     // "dono/repositório" whose last GitHub Actions run is shown (needs gh)
}

type DiskCfg struct {
	Name string `json:"name"`
	Path string `json:"path"`
}

// ButtonCfg is a deck button. Commands (argv) can only be written here, on the computer itself.
type ButtonCfg struct {
	ID     string   `json:"id"`
	Tab    string   `json:"tab"`
	Label  string   `json:"label"`
	Icon   string   `json:"icon"`
	Color  string   `json:"color"`
	Kind   string   `json:"kind"` // app | url | keys | media | cmd
	App    string   `json:"app,omitempty"`
	URL    string   `json:"url,omitempty"`
	Keys   string   `json:"keys,omitempty"`
	Media  string   `json:"media,omitempty"` // playpause | next | prev | volup | voldown | mute
	Argv   []string `json:"argv,omitempty"`
	Detail string   `json:"detail,omitempty"`
	Toggle string   `json:"toggle,omitempty"`
}

func ConfigPath() string {
	d := os.Getenv("MIRANTE_CONFIG")
	if d == "" {
		h, _ := os.UserHomeDir()
		d = filepath.Join(h, ".config", "mirante")
	}
	return filepath.Join(d, "agent.json")
}

func LoadConfig() (*Config, error) {
	p := ConfigPath()
	b, err := os.ReadFile(p)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("%s não existe (veja config/agent.example.json)", p)
		}
		return nil, err
	}
	if st, err := os.Stat(p); err == nil && st.Mode().Perm()&0o077 != 0 {
		return nil, fmt.Errorf("%s pode ser lido por outros usuários: rode `chmod 600 %s`", p, p)
	}
	c := &Config{}
	if err := json.Unmarshal(b, c); err != nil {
		return nil, fmt.Errorf("%s: %w", p, err)
	}
	u, err := url.Parse(c.Server)
	if err != nil || (u.Scheme != "https" && !(u.Scheme == "http" && (u.Hostname() == "127.0.0.1" || u.Hostname() == "localhost"))) {
		return nil, errors.New("server precisa ser https:// (ou http://127.0.0.1 no próprio servidor)")
	}
	if c.Token == "" {
		return nil, errors.New("token vazio")
	}
	return c, nil
}

func (c *Config) client(timeout time.Duration) (*http.Client, error) {
	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.Proxy = nil // never send the token to a proxy from the environment
	if c.Proxy != "" {
		u, err := url.Parse(c.Proxy)
		if err != nil || (u.Scheme != "socks5" && u.Scheme != "socks5h" && u.Scheme != "http") {
			return nil, errors.New("proxy inválido")
		}
		tr.Proxy = http.ProxyURL(u)
	}
	tr.MaxIdleConns, tr.IdleConnTimeout = 4, 90*time.Second
	return &http.Client{Transport: tr, Timeout: timeout}, nil
}

func on(b *bool) bool { return b == nil || *b }
