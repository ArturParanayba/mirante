package agent

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Config is ~/.config/mirante/agent.json (mode 0600: it holds this computer's token).
type Config struct {
	Server             string      `json:"server"`          // https://servidor.sua-rede.ts.net
	Token              string      `json:"token"`           // from `mirante server add-agent`
	Proxy              string      `json:"proxy,omitempty"` // socks5://localhost:1055 when Tailscale runs in userspace mode
	CA                 string      `json:"ca,omitempty"`    // home-network mode: the server's certificate authority (PEM)
	Disks              []DiskCfg   `json:"disks,omitempty"` // disks to show; "/" when empty
	ClaudeLimits       *bool       `json:"claudeLimits,omitempty"`
	CodexLimits        *bool       `json:"codexLimits,omitempty"`
	ApprovalTimeoutSec int         `json:"approvalTimeoutSec,omitempty"`
	Deck               []ButtonCfg `json:"deck,omitempty"`
	Docker             *bool       `json:"docker,omitempty"`    // report containers; on when Docker is installed
	CI                 []string    `json:"ci,omitempty"`        // "dono/repositório" whose last GitHub Actions run is shown (needs gh)
	GitHub             bool        `json:"github,omitempty"`    // PRs, issues and notifications of the gh user (needs gh)
	Music              bool        `json:"music,omitempty"`     // what Spotify or Music is playing (Mac; asks for Automação once)
	Batteries          *bool       `json:"batteries,omitempty"` // battery of the wireless peripherals; on unless false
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
	if err := CheckServerURL(c.Server); err != nil {
		return nil, err
	}
	if c.Token == "" {
		return nil, errors.New("token vazio")
	}
	return c, nil
}

// CheckServerURL accepts https, or plain http only to this computer or to the home network (home-network mode
// without HTTPS, which the setup page warns about).
func CheckServerURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return errors.New("endereço do servidor inválido")
	}
	if u.Scheme == "https" {
		return nil
	}
	h := u.Hostname()
	ip := net.ParseIP(h)
	if u.Scheme == "http" && (h == "localhost" || strings.HasSuffix(h, ".local") || (ip != nil && (ip.IsLoopback() || ip.IsPrivate()))) {
		return nil
	}
	return errors.New("server precisa ser https:// (ou http:// só no próprio computador ou na rede de casa)")
}

func (c *Config) client(timeout time.Duration) (*http.Client, error) {
	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.Proxy = nil // never send the token to a proxy from the environment
	if c.CA != "" {
		pool := x509.NewCertPool()
		if !pool.AppendCertsFromPEM([]byte(c.CA)) {
			return nil, errors.New("ca inválido no agent.json")
		}
		tr.TLSClientConfig = &tls.Config{RootCAs: pool, MinVersion: tls.VersionTLS12}
	}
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

// ReadConfig reads agent.json without checking it (the setup page edits it); an empty config when there is none.
func ReadConfig() (*Config, error) {
	b, err := os.ReadFile(ConfigPath())
	if errors.Is(err, os.ErrNotExist) {
		return &Config{}, nil
	}
	if err != nil {
		return nil, err
	}
	c := &Config{}
	if err := json.Unmarshal(b, c); err != nil {
		return nil, fmt.Errorf("%s: %w", ConfigPath(), err)
	}
	return c, nil
}

// SaveConfig writes agent.json with mode 0600 (it holds this computer's token), in one rename.
func SaveConfig(c *Config) error {
	p := ConfigPath()
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		return err
	}
	b, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	tmp := p + ".tmp"
	if err := os.WriteFile(tmp, append(b, '\n'), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, p)
}

// Ping checks that the server answers with this configuration.
func (c *Config) Ping(ctx context.Context) error {
	hc, err := c.client(8 * time.Second)
	if err != nil {
		return err
	}
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(c.Server, "/")+"/healthz", nil)
	res, err := hc.Do(req)
	if err != nil {
		return err
	}
	res.Body.Close()
	if res.StatusCode != 200 {
		return fmt.Errorf("HTTP %d", res.StatusCode)
	}
	return nil
}
