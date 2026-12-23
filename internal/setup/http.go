// Package setup is `mirante setup`: a page served only to this computer (127.0.0.1, a random port and a one-time
// key in the link) that does everything the terminal commands do. It closes after 30 minutes without use.
package setup

import (
	"bytes"
	"context"
	"crypto/subtle"
	"embed"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os/exec"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"time"

	"rsc.io/qr"

	"github.com/ArturParanayba/mirante/internal/agent"
	"github.com/ArturParanayba/mirante/internal/model"
	"github.com/ArturParanayba/mirante/internal/server"
)

//go:embed ui
var uiFS embed.FS

type page struct {
	key    string
	host   string
	mu     sync.Mutex
	last   time.Time
	cancel context.CancelFunc
}

// Run serves the setup page until the person finishes, 30 minutes pass without use, or ctx ends.
func Run(ctx context.Context, openBrowser bool) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	p := &page{key: randToken(16), host: ln.Addr().String(), last: time.Now(), cancel: cancel}
	mux := http.NewServeMux()
	ui, _ := fs.Sub(uiFS, "ui")
	mux.Handle("GET /", http.FileServer(http.FS(ui)))
	p.routes(mux)
	hs := &http.Server{Handler: p.guard(mux), ReadHeaderTimeout: 10 * time.Second}
	go func() {
		t := time.NewTicker(time.Minute)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				_ = hs.Close()
				return
			case <-t.C:
				p.mu.Lock()
				idle := time.Since(p.last) > 30*time.Minute
				p.mu.Unlock()
				if idle {
					cancel()
				}
			}
		}
	}()
	u := "http://" + p.host + "/#k=" + p.key
	fmt.Printf("Página de configuração do Mirante (só neste computador):\n  %s\nEla fecha sozinha depois de 30 minutos sem uso. Ctrl+C fecha agora.\n", u)
	if openBrowser {
		_ = openURL(u)
	}
	if err := hs.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

// guard accepts only this computer: the Host must be our own address (no DNS rebinding), changes need the key
// from the link, and other sites cannot call the API (custom header + same Origin).
func (p *page) guard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Cache-Control", "no-store")
		if r.Host != p.host {
			http.Error(w, "endereço recusado", http.StatusForbidden)
			return
		}
		if strings.HasPrefix(r.URL.Path, "/api/") {
			if subtle.ConstantTimeCompare([]byte(r.Header.Get("X-Setup-Key")), []byte(p.key)) != 1 {
				jsonErr(w, http.StatusUnauthorized, "link vencido: rode mirante setup de novo")
				return
			}
			if o := r.Header.Get("Origin"); o != "" && o != "http://"+p.host {
				jsonErr(w, http.StatusForbidden, "origem recusada")
				return
			}
			p.mu.Lock()
			p.last = time.Now()
			p.mu.Unlock()
		}
		next.ServeHTTP(w, r)
	})
}

func jsonOut(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func jsonErr(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

func readIn(w http.ResponseWriter, r *http.Request, v any) bool { return readInMax(w, r, v, 256<<10) }

func readInMax(w http.ResponseWriter, r *http.Request, v any, max int64) bool {
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, max)).Decode(v); err != nil {
		jsonErr(w, 400, "pedido inválido")
		return false
	}
	return true
}

// do runs a change and answers ok or the error; after a server change the server restarts to read it.
func do(w http.ResponseWriter, r *http.Request, restart string, f func() error) {
	if err := f(); err != nil {
		jsonErr(w, 400, err.Error())
		return
	}
	note := ""
	if restart != "" {
		if err := RestartService(r.Context(), restart); err != nil {
			note = "Salvo, mas não consegui reiniciar o " + map[string]string{"server": "servidor", "agent": "coletor"}[restart] + ": " + err.Error()
		}
	}
	jsonOut(w, map[string]any{"ok": true, "note": note})
}

// ---------- status ----------

type serverView struct {
	Mode      string               `json:"mode"`
	PublicURL string               `json:"publicUrl"`
	ReadOnly  bool                 `json:"internetReadOnly"`
	TLS       bool                 `json:"tls"`
	Agents    []server.AgentCfg    `json:"agents"`
	Calendars []server.CalendarCfg `json:"calendars"`
	Trello    *trelloView          `json:"trello"`
	Weather   string               `json:"weather"`
	Checks    []server.CheckCfg    `json:"checks"`
	Devices   []server.Device      `json:"devices"`
}

type trelloView struct {
	Keys    bool     `json:"keys"`
	Board   string   `json:"board"`
	Columns []string `json:"columns"`
	Done    string   `json:"done"`
}

type agentView struct {
	Server    string            `json:"server"`
	Joined    bool              `json:"joined"`
	Online    bool              `json:"online"`
	Docker    *bool             `json:"docker"`
	CI        []string          `json:"ci"`
	GitHub    bool              `json:"github"`
	Music     bool              `json:"music"`
	Batteries bool              `json:"batteries"`
	Deck      []agent.ButtonCfg `json:"deck"`
	Perms     *agent.Perms      `json:"perms"`
	Hooks     []HookState       `json:"hooks"`
	Sign      SignState         `json:"sign"`
	Svc       Service           `json:"service"`
}

func (p *page) status(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	out := map[string]any{"version": agent.Version, "os": runtime.GOOS, "host": hostName()}
	if sc, err := server.LoadConfig(); err == nil {
		v := serverView{Mode: sc.Mode, PublicURL: sc.PublicURL, TLS: sc.TLS, ReadOnly: sc.InternetReadOnly, Checks: sc.Checks, Devices: server.Devices()}
		for _, a := range sc.Agents {
			v.Agents = append(v.Agents, server.AgentCfg{ID: a.ID, Name: a.Name})
		}
		for _, c := range sc.Calendars {
			v.Calendars = append(v.Calendars, server.CalendarCfg{Name: c.Name, Color: c.Color})
		}
		if sc.Trello != nil {
			v.Trello = &trelloView{Keys: sc.Trello.Key != "" && sc.Trello.Token != "", Board: sc.Trello.Board, Columns: sc.Trello.Columns, Done: sc.Trello.Done}
		}
		if sc.Weather != nil {
			v.Weather = sc.Weather.Place
		}
		if sc.Mode == "" && sc.PublicURL == "" && strings.HasPrefix(sc.Listen, "127.0.0.1") {
			v.Mode = "antigo" // configured before the setup page: Tailscale serve by hand
		}
		out["server"] = v
		out["serverService"] = ServiceState(ctx, "server")
	}
	ac, _ := agent.ReadConfig()
	av := agentView{Hooks: HookStates(), Sign: Signature(ctx, ""), Svc: ServiceState(ctx, "agent"), Perms: agent.ReadPerms()}
	if ac != nil {
		av.Server, av.Joined, av.Docker, av.CI, av.GitHub, av.Music, av.Batteries, av.Deck = ac.Server, ac.Server != "" && ac.Token != "", ac.Docker, ac.CI, ac.GitHub, ac.Music, ac.Batteries == nil || *ac.Batteries, ac.Deck
		if av.Joined {
			pc, cancel := context.WithTimeout(ctx, 4*time.Second)
			av.Online = ac.Ping(pc) == nil
			cancel()
		}
	}
	out["agent"] = av
	jsonOut(w, out)
}

// ---------- routes ----------

var (
	nameRe  = regexp.MustCompile(`^[\p{L}\p{N} ._'-]{1,40}$`)
	repoRe  = regexp.MustCompile(`^[A-Za-z0-9_.-]{1,40}/[A-Za-z0-9_.-]{1,100}$`)
	btnIDRe = regexp.MustCompile(`^[a-z0-9-]{1,40}$`)
	iconRe  = regexp.MustCompile(`^[a-z0-9-]{1,40}$`)
)

func (p *page) routes(m *http.ServeMux) {
	m.HandleFunc("GET /api/status", p.status)
	m.HandleFunc("GET /api/network", func(w http.ResponseWriter, r *http.Request) {
		jsonOut(w, map[string]any{"tailscale": TailscaleState(r.Context()), "lan": LANState(r.Context())})
	})
	m.HandleFunc("POST /api/tailscale/funnel", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ On bool }
		if !readIn(w, r, &in) {
			return
		}
		do(w, r, "", func() error { return TailscaleFunnel(r.Context(), in.On) })
	})
	m.HandleFunc("POST /api/internet", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ ReadOnly bool }
		if !readIn(w, r, &in) {
			return
		}
		do(w, r, "server", func() error { return server.PutInternet(in.ReadOnly) })
	})
	m.HandleFunc("POST /api/devices/remove", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ ID string }
		if !readIn(w, r, &in) {
			return
		}
		do(w, r, "", func() error { return server.RemoveDevice(in.ID) })
	})
	m.HandleFunc("GET /api/update", func(w http.ResponseWriter, r *http.Request) {
		jsonOut(w, CheckUpdate(r.Context()))
	})
	m.HandleFunc("POST /api/update", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Tag string }
		if !readIn(w, r, &in) {
			return
		}
		v, err := Update(r.Context(), in.Tag)
		if err != nil {
			jsonErr(w, 400, err.Error())
			return
		}
		jsonOut(w, map[string]any{"ok": true, "version": v})
	})
	m.HandleFunc("POST /api/update/rollback", func(w http.ResponseWriter, r *http.Request) {
		v, err := Rollback(r.Context())
		if err != nil {
			jsonErr(w, 400, err.Error())
			return
		}
		jsonOut(w, map[string]any{"ok": true, "version": v})
	})
	m.HandleFunc("POST /api/network", func(w http.ResponseWriter, r *http.Request) {
		var in NetChoice
		if !readIn(w, r, &in) {
			return
		}
		u, err := ApplyNetwork(r.Context(), in)
		if err != nil {
			jsonErr(w, 400, err.Error())
			return
		}
		// a collector on this computer that talks to this server follows the new address
		if ac, _ := agent.ReadConfig(); ac != nil && isLocalServer(ac.Server) {
			if err := localAgent(r.Context(), hostName()); err == nil {
				_ = RestartService(r.Context(), "agent")
			}
		}
		_ = RestartService(r.Context(), "server")
		jsonOut(w, map[string]any{"ok": true, "url": u})
	})
	// "only this computer": server + collector here, both as services
	m.HandleFunc("POST /api/solo", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Name string `json:"name"`
		}
		if !readIn(w, r, &in) {
			return
		}
		if in.Name == "" {
			in.Name = hostName()
		}
		do(w, r, "", func() error {
			if _, err := server.LoadConfig(); err != nil {
				return errors.New("escolha primeiro a conexão")
			}
			if err := localAgent(r.Context(), in.Name); err != nil {
				return err
			}
			if err := InstallService(r.Context(), "server"); err != nil {
				return err
			}
			return InstallService(r.Context(), "agent")
		})
	})
	m.HandleFunc("POST /api/service/{role}", func(w http.ResponseWriter, r *http.Request) {
		do(w, r, "", func() error { return InstallService(r.Context(), r.PathValue("role")) })
	})
	m.HandleFunc("POST /api/restart/{role}", func(w http.ResponseWriter, r *http.Request) {
		role := r.PathValue("role")
		if role != "server" && role != "agent" {
			jsonErr(w, 400, "papel inválido")
			return
		}
		do(w, r, role, func() error { return nil })
	})

	// computers and tablets
	m.HandleFunc("POST /api/invite", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Name string }
		if !readIn(w, r, &in) {
			return
		}
		if !nameRe.MatchString(strings.TrimSpace(in.Name)) {
			jsonErr(w, 400, "dê um nome ao computador")
			return
		}
		code, err := NewInvite(strings.TrimSpace(in.Name))
		if err != nil {
			jsonErr(w, 400, err.Error())
			return
		}
		_ = RestartService(r.Context(), "server")
		jsonOut(w, map[string]any{"ok": true, "code": code})
	})
	m.HandleFunc("DELETE /api/agents/{id}", func(w http.ResponseWriter, r *http.Request) {
		do(w, r, "server", func() error { return server.RemoveAgent(r.PathValue("id")) })
	})
	m.HandleFunc("POST /api/pair", func(w http.ResponseWriter, r *http.Request) {
		sc, err := server.LoadConfig()
		if err != nil || sc.PublicURL == "" {
			jsonErr(w, 400, "escolha primeiro como o servidor é acessado (Conexão)")
			return
		}
		var in struct{ Internet bool }
		_ = json.NewDecoder(io.LimitReader(r.Body, 1024)).Decode(&in)
		code, err := server.NewPairCodeFor(in.Internet)
		if err != nil {
			jsonErr(w, 500, err.Error())
			return
		}
		link := strings.TrimRight(sc.PublicURL, "/") + "/#pair=" + code
		out := map[string]any{"ok": true, "code": code, "url": link}
		out["qr"] = qrPNG(link)
		if sc.Mode == "lan" && sc.TLS {
			out["profile"] = caLink(sc.PublicURL, "mirante-ca.mobileconfig")
			out["androidCert"] = caLink(sc.PublicURL, "mirante-ca.crt")
			out["profileQr"] = qrPNG(out["profile"].(string))
		}
		jsonOut(w, out)
	})

	// calendars, Trello, weather, sites
	m.HandleFunc("POST /api/calendars", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Name, Color, URL string }
		if !readIn(w, r, &in) {
			return
		}
		do(w, r, "server", func() error { return server.PutCalendar(in.Name, in.Color, in.URL) })
	})
	m.HandleFunc("DELETE /api/calendars/{name}", func(w http.ResponseWriter, r *http.Request) {
		do(w, r, "server", func() error { return server.DeleteCalendar(r.PathValue("name")) })
	})
	m.HandleFunc("POST /api/trello/key", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Key, Token string }
		if !readIn(w, r, &in) {
			return
		}
		do(w, r, "", func() error { return server.PutTrelloKey(r.Context(), in.Key, in.Token) })
	})
	m.HandleFunc("GET /api/trello/boards", func(w http.ResponseWriter, r *http.Request) {
		b, err := server.TrelloBoards(r.Context())
		if err != nil {
			jsonErr(w, 400, err.Error())
			return
		}
		jsonOut(w, b)
	})
	m.HandleFunc("GET /api/trello/lists", func(w http.ResponseWriter, r *http.Request) {
		l, err := server.TrelloLists(r.Context(), r.URL.Query().Get("board"))
		if err != nil {
			jsonErr(w, 400, err.Error())
			return
		}
		jsonOut(w, l)
	})
	m.HandleFunc("POST /api/trello/board", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Board   string   `json:"board"`
			Columns []string `json:"columns"`
			Done    string   `json:"done"`
		}
		if !readIn(w, r, &in) {
			return
		}
		do(w, r, "server", func() error { return server.PutTrelloBoard(in.Board, in.Columns, in.Done) })
	})
	m.HandleFunc("DELETE /api/trello", func(w http.ResponseWriter, r *http.Request) {
		do(w, r, "server", server.RemoveTrello)
	})
	m.HandleFunc("GET /api/weather/search", func(w http.ResponseWriter, r *http.Request) {
		ps, err := server.FindPlaces(r.Context(), r.URL.Query().Get("q"))
		if err != nil {
			jsonErr(w, 400, err.Error())
			return
		}
		jsonOut(w, ps)
	})
	m.HandleFunc("POST /api/weather", func(w http.ResponseWriter, r *http.Request) {
		var in server.Place
		if !readIn(w, r, &in) {
			return
		}
		do(w, r, "server", func() error { return server.PutWeather(in) })
	})
	m.HandleFunc("DELETE /api/weather", func(w http.ResponseWriter, r *http.Request) {
		do(w, r, "server", server.RemoveWeather)
	})
	m.HandleFunc("POST /api/checks", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Name, URL, Expect string }
		if !readIn(w, r, &in) {
			return
		}
		do(w, r, "server", func() error { return server.PutCheck(in.Name, in.URL, in.Expect) })
	})
	m.HandleFunc("DELETE /api/checks/{name}", func(w http.ResponseWriter, r *http.Request) {
		do(w, r, "server", func() error { return server.DeleteCheck(r.PathValue("name")) })
	})

	// this computer's collector
	m.HandleFunc("POST /api/join", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Code string }
		if !readIn(w, r, &in) {
			return
		}
		do(w, r, "", func() error {
			if err := Join(r.Context(), in.Code); err != nil {
				return err
			}
			return InstallService(r.Context(), "agent")
		})
	})
	m.HandleFunc("POST /api/collector", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Docker    bool     `json:"docker"`
			CI        []string `json:"ci"`
			GitHub    bool     `json:"github"`
			Music     bool     `json:"music"`
			Batteries *bool    `json:"batteries"`
		}
		if !readIn(w, r, &in) {
			return
		}
		do(w, r, "agent", func() error {
			for _, c := range in.CI {
				if !repoRe.MatchString(c) {
					return fmt.Errorf("repositório inválido: %q (use dono/nome)", c)
				}
			}
			c, err := agent.ReadConfig()
			if err != nil {
				return err
			}
			c.Docker, c.CI, c.GitHub, c.Music = &in.Docker, in.CI, in.GitHub, in.Music
			if in.Batteries != nil { // a page still open from an older version does not send it
				c.Batteries = in.Batteries
			}
			return agent.SaveConfig(c)
		})
	})
	m.HandleFunc("GET /api/gh/repos", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
		defer cancel()
		out, err := exec.CommandContext(ctx, "gh", "api", "user/repos?per_page=100&sort=pushed", "--jq", ".[].full_name").Output()
		if err != nil {
			jsonErr(w, 400, "o gh não está instalado ou não está autenticado (gh auth login)")
			return
		}
		jsonOut(w, strings.Fields(string(out)))
	})
	m.HandleFunc("POST /api/deck", p.saveDeck)
	m.HandleFunc("GET /api/layout", func(w http.ResponseWriter, r *http.Request) {
		jsonOut(w, server.NewLayoutInfo(server.LoadLayout()))
	})
	m.HandleFunc("POST /api/layout", func(w http.ResponseWriter, r *http.Request) {
		var l model.Layout
		if !readInMax(w, r, &l, 1<<20) {
			return
		}
		do(w, r, "", func() error { return server.SaveLayout(&l) })
	})
	m.HandleFunc("GET /api/hooks/{tool}", func(w http.ResponseWriter, r *http.Request) {
		d, file, err := HookPreview(r.PathValue("tool"), r.URL.Query().Get("on") != "0")
		if err != nil {
			jsonErr(w, 400, err.Error())
			return
		}
		jsonOut(w, map[string]any{"diff": d, "file": file})
	})
	m.HandleFunc("POST /api/hooks/{tool}", func(w http.ResponseWriter, r *http.Request) {
		on := r.URL.Query().Get("on") != "0"
		do(w, r, "", func() error { return HookApply(r.PathValue("tool"), on) })
	})
	m.HandleFunc("POST /api/sign", func(w http.ResponseWriter, r *http.Request) {
		do(w, r, "agent", func() error { return Sign(r.Context(), "") })
	})
	m.HandleFunc("POST /api/pane/{key}", func(w http.ResponseWriter, r *http.Request) {
		do(w, r, "", func() error { return OpenPane(r.PathValue("key")) })
	})
	m.HandleFunc("POST /api/perms/check", func(w http.ResponseWriter, r *http.Request) {
		do(w, r, "agent", func() error { return nil }) // the collector checks again when it starts
	})
	m.HandleFunc("POST /api/done", func(w http.ResponseWriter, r *http.Request) {
		jsonOut(w, map[string]bool{"ok": true})
		go func() { time.Sleep(300 * time.Millisecond); p.cancel() }()
	})
}

// qrPNG draws a QR code (8 pixels per module, 4 modules of margin) as a data: URL.
func qrPNG(text string) string {
	q, err := qr.Encode(text, qr.M)
	if err != nil {
		return ""
	}
	const scale, margin = 8, 4
	n := (q.Size + 2*margin) * scale
	img := image.NewGray(image.Rect(0, 0, n, n))
	for i := range img.Pix {
		img.Pix[i] = 0xff
	}
	for y := 0; y < q.Size; y++ {
		for x := 0; x < q.Size; x++ {
			if q.Black(x, y) {
				for dy := 0; dy < scale; dy++ {
					for dx := 0; dx < scale; dx++ {
						img.SetGray((x+margin)*scale+dx, (y+margin)*scale+dy, color.Gray{})
					}
				}
			}
		}
	}
	var b bytes.Buffer
	if png.Encode(&b, img) != nil {
		return ""
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(b.Bytes())
}

func caLink(public, file string) string {
	// the CA files are served over plain HTTP on the next port: a tablet that does not trust the CA yet can fetch them
	h, port, err := net.SplitHostPort(strings.TrimPrefix(strings.TrimPrefix(public, "https://"), "http://"))
	if err != nil {
		return ""
	}
	n := 0
	fmt.Sscanf(port, "%d", &n)
	return fmt.Sprintf("http://%s/%s", net.JoinHostPort(h, fmt.Sprint(n+1)), file)
}

func isLocalServer(u string) bool {
	sc, err := server.LoadConfig()
	if err != nil {
		return false
	}
	return strings.HasPrefix(u, "http://127.0.0.1:") || (sc.PublicURL != "" && u == sc.PublicURL)
}

// saveDeck replaces the deck with the buttons from the page. The page may only make app, link, shortcut and media
// buttons; command buttons can only be written in agent.json by hand, and the ones there are kept as they are.
func (p *page) saveDeck(w http.ResponseWriter, r *http.Request) {
	var in []agent.ButtonCfg
	if !readIn(w, r, &in) {
		return
	}
	do(w, r, "agent", func() error {
		c, err := agent.ReadConfig()
		if err != nil {
			return err
		}
		cmds := map[string]agent.ButtonCfg{}
		for _, b := range c.Deck {
			if b.Kind == "cmd" {
				cmds[b.ID] = b
			}
		}
		seen := map[string]bool{}
		var out []agent.ButtonCfg
		for _, b := range in {
			if seen[b.ID] || !btnIDRe.MatchString(b.ID) {
				return fmt.Errorf("botão com identificador inválido ou repetido: %q", b.ID)
			}
			seen[b.ID] = true
			if b.Kind == "cmd" {
				old, ok := cmds[b.ID]
				if !ok {
					return errors.New("botões de comando só podem ser criados no agent.json")
				}
				old.Tab, old.Label, old.Icon, old.Color = b.Tab, b.Label, b.Icon, b.Color
				out = append(out, old)
				continue
			}
			if err := checkButton(b); err != nil {
				return err
			}
			out = append(out, agent.ButtonCfg{ID: b.ID, Tab: b.Tab, Label: b.Label, Icon: b.Icon, Color: b.Color, Kind: b.Kind,
				App: b.App, URL: b.URL, Keys: b.Keys, Media: b.Media, Detail: b.Detail, Toggle: b.Toggle})
		}
		c.Deck = out
		return agent.SaveConfig(c)
	})
}

func checkButton(b agent.ButtonCfg) error {
	if strings.TrimSpace(b.Label) == "" || len(b.Label) > 30 || len(b.Detail) > 80 {
		return fmt.Errorf("botão %q: nome de 1 a 30 letras", b.Label)
	}
	if b.Icon != "" && !iconRe.MatchString(b.Icon) {
		return fmt.Errorf("botão %q: ícone inválido", b.Label)
	}
	if b.Color != "" && !regexp.MustCompile(`^#[0-9a-fA-F]{6}$`).MatchString(b.Color) {
		return fmt.Errorf("botão %q: cor inválida", b.Label)
	}
	switch b.Tab {
	case "fav", "apps", "proj", "media", "sys":
	default:
		return fmt.Errorf("botão %q: aba inválida", b.Label)
	}
	ok := false
	switch b.Kind {
	case "app":
		ok = model.ValidApp(b.App)
	case "url":
		ok = model.ValidURL(b.URL)
	case "keys":
		_, ok = model.ParseKeys(b.Keys)
	case "media":
		switch b.Media {
		case "playpause", "next", "prev", "volup", "voldown", "mute":
			ok = true
		}
	}
	if !ok {
		return fmt.Errorf("botão %q: o que ele faz está inválido", b.Label)
	}
	return nil
}
