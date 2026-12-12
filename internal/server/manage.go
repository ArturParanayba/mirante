package server

// Non-interactive changes to server.json, shared by the terminal commands and the setup page (`mirante setup`).
// Each one loads the file, checks its input, saves, and returns an error in Portuguese for the person.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/url"
	"regexp"
	"strings"
	"time"
)

var (
	colorRe    = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)
	trelloKey  = regexp.MustCompile(`^[0-9a-f]{32}$`)
	trelloTok  = regexp.MustCompile(`^[A-Za-z0-9]{60,100}$`)
	agentIDRe  = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,30}$`)
	errNoField = errors.New("preencha todos os campos")
)

// Exists says whether server.json is there.
func Exists() bool { _, err := LoadConfig(); return err == nil }

// InitWith writes a new server.json with the given network settings, unless one exists.
func InitWith(n Network) error {
	if _, err := LoadConfig(); err == nil {
		return nil
	}
	c := &Config{Listen: "127.0.0.1:8787", SecureCookie: true, ApprovalTimeoutSec: 540, Agents: []AgentCfg{}, Calendars: []CalendarCfg{}}
	n.apply(c)
	return SaveConfig(c)
}

func update(f func(c *Config) error) error {
	c, err := LoadConfig()
	if err != nil {
		return err
	}
	if err := f(c); err != nil {
		return err
	}
	return SaveConfig(c)
}

// NewAgent registers a computer (or gives it a new token) and returns the token. Only its hash is stored.
func NewAgent(id, name string) (string, error) {
	if !agentIDRe.MatchString(id) {
		return "", errors.New("identificador inválido: use letras minúsculas, números e hífen")
	}
	name = strings.TrimSpace(name)
	if name == "" || len(name) > 40 {
		return "", errors.New("dê um nome ao computador (até 40 letras)")
	}
	tok := "mir_" + randToken(32)
	return tok, update(func(c *Config) error {
		for i := range c.Agents {
			if c.Agents[i].ID == id {
				c.Agents[i].TokenSHA256, c.Agents[i].Name = hashToken(tok), name
				return nil
			}
		}
		c.Agents = append(c.Agents, AgentCfg{ID: id, Name: name, TokenSHA256: hashToken(tok)})
		return nil
	})
}

// Slug turns a computer name into an identifier ("Mac mini" → "mac-mini").
func Slug(name string) string {
	id := strings.Trim(regexp.MustCompile(`[^a-z0-9]+`).ReplaceAllString(strings.ToLower(fold(name)), "-"), "-")
	if id == "" {
		id = "computador"
	}
	if len(id) > 24 {
		id = strings.Trim(id[:24], "-")
	}
	return id
}

// AgentID returns a free identifier for a new computer ("mac-mini", then "mac-mini-2").
func AgentID(name string) string {
	id := Slug(name)
	c, err := LoadConfig()
	if err != nil {
		return id
	}
	used := map[string]bool{}
	for _, a := range c.Agents {
		used[a.ID] = true
	}
	for i, base := 2, id; used[id]; i++ {
		id = fmt.Sprintf("%s-%d", base, i)
	}
	return id
}

func fold(s string) string {
	return strings.NewReplacer("á", "a", "à", "a", "â", "a", "ã", "a", "é", "e", "ê", "e", "í", "i", "ó", "o", "ô", "o",
		"õ", "o", "ú", "u", "ç", "c", "Á", "a", "É", "e", "Í", "i", "Ó", "o", "Ú", "u", "Ç", "c").Replace(s)
}

func RemoveAgent(id string) error {
	return update(func(c *Config) error {
		out := c.Agents[:0]
		for _, a := range c.Agents {
			if a.ID != id {
				out = append(out, a)
			}
		}
		if len(out) == len(c.Agents) {
			return fmt.Errorf("não há computador %q", id)
		}
		c.Agents = out
		if c.LinksMachine == id {
			c.LinksMachine = ""
		}
		return nil
	})
}

// PutCalendar adds or replaces a calendar. The address is the calendar's secret iCal link.
func PutCalendar(name, color, raw string) error {
	name, raw = strings.TrimSpace(name), strings.TrimSpace(raw)
	if name == "" || len(name) > 30 {
		return errors.New("dê um nome à agenda (até 30 letras)")
	}
	if !colorRe.MatchString(color) {
		return errors.New("cor no formato #rrggbb, por exemplo #60a5fa")
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil || strings.ContainsAny(raw, " \t") {
		return errors.New("o endereço precisa começar com https:// (no Google: Configurações → a agenda → Integrar agenda → Endereço secreto no formato iCal)")
	}
	return update(func(c *Config) error {
		for i := range c.Calendars {
			if c.Calendars[i].Name == name {
				c.Calendars[i].Color, c.Calendars[i].URL = color, raw
				return nil
			}
		}
		c.Calendars = append(c.Calendars, CalendarCfg{Name: name, Color: color, URL: raw})
		return nil
	})
}

func DeleteCalendar(name string) error {
	return update(func(c *Config) error {
		out := c.Calendars[:0]
		for _, k := range c.Calendars {
			if k.Name != name {
				out = append(out, k)
			}
		}
		if len(out) == len(c.Calendars) {
			return fmt.Errorf("não há agenda chamada %q", name)
		}
		c.Calendars = out
		return nil
	})
}

// PutTrelloKey checks the key and the token against Trello and saves them.
func PutTrelloKey(ctx context.Context, key, tok string) error {
	key, tok = strings.TrimSpace(key), strings.TrimSpace(tok)
	if !trelloKey.MatchString(key) {
		return errors.New("a chave tem 32 letras e números (0-9, a-f); confira se copiou a API key, e não o secret")
	}
	if !trelloTok.MatchString(tok) {
		return errors.New("token inválido: copie o texto inteiro que o Trello mostrou depois de Permitir")
	}
	if _, err := get(ctx, "https://api.trello.com/1/members/me?fields=id", (&TrelloCfg{Key: key, Token: tok}).auth(), 1<<20); err != nil {
		return fmt.Errorf("o Trello recusou a chave ou o token (%v)", err)
	}
	return update(func(c *Config) error {
		if c.Trello == nil {
			c.Trello = &TrelloCfg{}
		}
		c.Trello.Key, c.Trello.Token = key, tok
		return nil
	})
}

type Named struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func trelloAuth() (*TrelloCfg, error) {
	c, err := LoadConfig()
	if err != nil {
		return nil, err
	}
	if c.Trello == nil || c.Trello.Key == "" || c.Trello.Token == "" {
		return nil, errors.New("guarde a chave e o token do Trello primeiro")
	}
	return c.Trello, nil
}

// TrelloBoards lists the open boards the token can see.
func TrelloBoards(ctx context.Context) ([]Named, error) {
	t, err := trelloAuth()
	if err != nil {
		return nil, err
	}
	b, err := get(ctx, "https://api.trello.com/1/members/me/boards?filter=open&fields=name,shortLink", t.auth(), 4<<20)
	if err != nil {
		return nil, fmt.Errorf("Trello: %v", err)
	}
	var r []struct{ Name, ShortLink string }
	if json.Unmarshal(b, &r) != nil {
		return nil, errors.New("resposta do Trello inválida")
	}
	out := make([]Named, 0, len(r))
	for _, x := range r {
		out = append(out, Named{ID: x.ShortLink, Name: x.Name})
	}
	return out, nil
}

// TrelloLists lists the open lists of a board, in order.
func TrelloLists(ctx context.Context, board string) ([]string, error) {
	t, err := trelloAuth()
	if err != nil {
		return nil, err
	}
	b, err := get(ctx, "https://api.trello.com/1/boards/"+url.PathEscape(board)+"/lists?filter=open&fields=name,pos", t.auth(), 4<<20)
	if err != nil {
		return nil, fmt.Errorf("Trello: %v", err)
	}
	var r []struct{ Name string }
	if json.Unmarshal(b, &r) != nil {
		return nil, errors.New("resposta do Trello inválida")
	}
	out := make([]string, 0, len(r))
	for _, x := range r {
		out = append(out, x.Name)
	}
	return out, nil
}

// PutTrelloBoard picks the board, its three fixed columns and the list of finished cards.
func PutTrelloBoard(board string, columns []string, done string) error {
	if board == "" || len(columns) > 3 {
		return errors.New("escolha o quadro e até três colunas")
	}
	return update(func(c *Config) error {
		if c.Trello == nil || c.Trello.Key == "" {
			return errors.New("guarde a chave e o token do Trello primeiro")
		}
		if c.Trello.Board != board {
			c.Trello.Extra, c.Trello.MoveTo, c.Trello.Filters, c.Trello.Hide, c.Trello.Title = nil, nil, nil, nil, ""
		}
		c.Trello.Board, c.Trello.Columns, c.Trello.Done = board, columns, done
		return nil
	})
}

func RemoveTrello() error {
	return update(func(c *Config) error { c.Trello = nil; return nil })
}

// Place is a city found by the Open-Meteo geocoding service.
type Place struct {
	Name    string  `json:"name"`
	Region  string  `json:"region"`
	Country string  `json:"country"`
	Lat     float64 `json:"lat"`
	Lon     float64 `json:"lon"`
}

func FindPlaces(ctx context.Context, city string) ([]Place, error) {
	city = strings.TrimSpace(city)
	if city == "" {
		return nil, errors.New("digite o nome da cidade")
	}
	q := url.Values{"name": {city}, "count": {"6"}, "language": {"pt"}, "format": {"json"}}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	b, err := get(ctx, "https://geocoding-api.open-meteo.com/v1/search?"+q.Encode(), nil, 1<<20)
	if err != nil {
		return nil, fmt.Errorf("busca da cidade: %w", err)
	}
	var r struct {
		Results []struct {
			Name, Admin1, Country string
			Latitude, Longitude   float64
		} `json:"results"`
	}
	if json.Unmarshal(b, &r) != nil || len(r.Results) == 0 {
		return nil, fmt.Errorf("não achei %q: tente o nome da cidade sem o estado", city)
	}
	out := []Place{}
	for _, g := range r.Results {
		out = append(out, Place{Name: g.Name, Region: g.Admin1, Country: g.Country, Lat: g.Latitude, Lon: g.Longitude})
	}
	return out, nil
}

func PutWeather(p Place) error {
	if p.Name == "" || p.Lat < -90 || p.Lat > 90 || p.Lon < -180 || p.Lon > 180 {
		return errors.New("cidade inválida")
	}
	return update(func(c *Config) error { c.Weather = &WeatherCfg{Place: p.Name, Lat: p.Lat, Lon: p.Lon}; return nil })
}

func RemoveWeather() error { return update(func(c *Config) error { c.Weather = nil; return nil }) }

func PutCheck(name, raw, expect string) error {
	name, raw = strings.TrimSpace(name), strings.TrimSpace(raw)
	u, err := url.Parse(raw)
	if name == "" || len(name) > 30 {
		return errors.New("dê um nome ao site (até 30 letras)")
	}
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" || u.User != nil {
		return errors.New("o endereço precisa começar com https:// ou http://")
	}
	return update(func(c *Config) error {
		for i := range c.Checks {
			if c.Checks[i].Name == name {
				c.Checks[i] = CheckCfg{Name: name, URL: raw, Expect: expect}
				return nil
			}
		}
		c.Checks = append(c.Checks, CheckCfg{Name: name, URL: raw, Expect: expect})
		return nil
	})
}

func DeleteCheck(name string) error {
	return update(func(c *Config) error {
		out := c.Checks[:0]
		for _, k := range c.Checks {
			if k.Name != name {
				out = append(out, k)
			}
		}
		if len(out) == len(c.Checks) {
			return fmt.Errorf("não há site chamado %q", name)
		}
		c.Checks = out
		return nil
	})
}

// Devices lists the paired tablets (names and dates; never the tokens).
func Devices() []Device {
	s := loadStored()
	out := make([]Device, 0, len(s.Devices))
	for _, d := range s.Devices {
		out = append(out, Device{Name: d.Name, ID: deviceID(d.TokenSHA256), CreatedAt: d.CreatedAt, SeenAt: d.SeenAt})
	}
	return out
}

// ---------- network ----------

// Network is how tablets and computers reach the server.
//
//   - tailscale: the server listens on 127.0.0.1 and `tailscale serve` publishes it with HTTPS on the tailnet.
//   - lan: the server listens on one address of the home network; with TLS it uses a local certificate authority
//     that the tablet trusts after installing a profile.
type Network struct {
	Mode      string `json:"mode"` // tailscale | lan
	Listen    string `json:"listen"`
	PublicURL string `json:"publicUrl"`
	TLS       bool   `json:"tls"`
}

func (n Network) apply(c *Config) {
	if n.Mode == "" {
		return
	}
	c.Mode, c.PublicURL, c.TLS = n.Mode, n.PublicURL, n.TLS
	if n.Listen != "" {
		c.Listen = n.Listen
	}
	c.SecureCookie = n.Mode == "tailscale" || n.TLS
}

func PutNetwork(n Network) error {
	if n.Mode != "tailscale" && n.Mode != "lan" {
		return errors.New("modo de conexão inválido")
	}
	return update(func(c *Config) error {
		n.apply(c)
		return checkListen(c)
	})
}

// checkListen keeps the server off public interfaces: loopback, a Tailscale address, or (in home-network mode) one
// private address of the home network. Never 0.0.0.0.
func checkListen(c *Config) error {
	host, _, err := net.SplitHostPort(c.Listen)
	if err != nil {
		return errors.New("listen inválido: use IP:porta")
	}
	if host == "127.0.0.1" || host == "::1" || host == "localhost" {
		return nil
	}
	ip := net.ParseIP(host)
	if ip != nil && strings.HasPrefix(host, "100.") {
		return nil
	}
	if c.Mode == "lan" && ip != nil && ip.IsPrivate() {
		return nil
	}
	return errors.New("listen precisa ser 127.0.0.1 (atrás do `tailscale serve`), um IP do Tailscale (100.x) ou, no modo rede de casa, um IP da rede local: nunca 0.0.0.0")
}
