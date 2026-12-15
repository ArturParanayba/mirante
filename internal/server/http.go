package server

import (
	"context"
	"crypto/subtle"
	"crypto/tls"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/ArturParanayba/mirante/internal/model"
	"github.com/ArturParanayba/mirante/web"
)

const cookieName = "mirante_dev"

type srv struct {
	h       *Hub
	pairMu  sync.Mutex
	pairTry []time.Time
}

// Run starts the server and blocks until ctx ends.
func Run(ctx context.Context) error {
	cfg, err := LoadConfig()
	if err != nil {
		return err
	}
	if err := checkListen(cfg); err != nil {
		return err
	}
	h := NewHub(cfg)
	s := &srv{h: h}
	go h.broadcast(ctx)
	go h.watchLayout(ctx)
	go h.watchStatus(ctx)
	go h.calendars(ctx)
	go h.trelloLoop(ctx)
	go h.weatherLoop(ctx)
	go h.checksLoop(ctx)

	mux := http.NewServeMux()
	static, _ := fs.Sub(web.FS, ".")
	files := http.FileServer(http.FS(static))
	mux.Handle("GET /", files)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("ok")) })
	mux.HandleFunc("GET /mirante-ca.mobileconfig", caProfile)
	mux.HandleFunc("GET /mirante-ca.crt", caCert)

	mux.HandleFunc("POST /api/pair", s.pair)
	mux.HandleFunc("GET /api/state", s.device(s.state))
	mux.HandleFunc("GET /api/stream", s.device(s.stream))
	mux.HandleFunc("POST /api/approvals/{id}", s.device(s.decide))
	mux.HandleFunc("POST /api/deck/{machine}/{button}", s.device(s.fire))
	mux.HandleFunc("POST /api/custom", s.device(s.addCustom))
	mux.HandleFunc("DELETE /api/custom/{id}", s.device(s.delCustom))
	mux.HandleFunc("POST /api/meeting/{action}", s.device(s.meeting))
	mux.HandleFunc("POST /api/cards/{id}/move", s.device(s.move))
	mux.HandleFunc("POST /api/cards/{id}/open", s.device(s.openCard))
	mux.HandleFunc("POST /api/services/open", s.device(s.openService))
	mux.HandleFunc("POST /api/sessions/focus", s.device(s.focusSession))
	mux.HandleFunc("GET /api/layout", s.device(s.getLayout))
	mux.HandleFunc("PUT /api/layout", s.device(s.putLayout))
	mux.HandleFunc("POST /api/github/open", s.device(s.openGitHub))
	mux.HandleFunc("PUT /api/notes/{id}", s.device(s.putNote))
	mux.HandleFunc("POST /api/favs", s.device(s.putFav))
	mux.HandleFunc("POST /api/music/{action}", s.device(s.musicAction))

	mux.HandleFunc("POST /agent/v1/report", s.agent(s.report))
	mux.HandleFunc("GET /agent/v1/commands", s.agent(s.commands))
	mux.HandleFunc("POST /agent/v1/results", s.agent(s.results))
	mux.HandleFunc("POST /agent/v1/approvals", s.agent(s.approval))
	mux.HandleFunc("POST /agent/v1/events", s.agent(s.hookEvent))
	mux.HandleFunc("POST /agent/v1/values", s.agent(s.pushValue))

	hs := &http.Server{Addr: cfg.Listen, Handler: headers(mux), ReadHeaderTimeout: 10 * time.Second, IdleTimeout: 120 * time.Second}
	go func() {
		<-ctx.Done()
		h.saveStored()
		sh, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = hs.Shutdown(sh)
	}()
	if cfg.TLS {
		hs.TLSConfig = &tls.Config{MinVersion: tls.VersionTLS12}
		go caHelper(ctx, cfg.Listen)
		log.Printf("Mirante ouvindo em https://%s", cfg.Listen)
		err = hs.ListenAndServeTLS(ServerCertPath(), serverKeyPath())
	} else {
		log.Printf("Mirante ouvindo em http://%s", cfg.Listen)
		err = hs.ListenAndServe()
	}
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

// caProfile and caCert hand out the home-network certificate authority (public data) so a tablet can trust it.
func caProfile(w http.ResponseWriter, r *http.Request) {
	b, err := MobileConfig()
	if err != nil {
		fail(w, http.StatusNotFound, err.Error())
		return
	}
	w.Header().Set("Content-Type", "application/x-apple-aspen-config")
	w.Header().Set("Content-Disposition", `attachment; filename="mirante-ca.mobileconfig"`)
	w.Write(b)
}

func caCert(w http.ResponseWriter, r *http.Request) {
	c, err := readCert(caCertPath())
	if err != nil {
		fail(w, http.StatusNotFound, "ainda não há certificado da rede de casa")
		return
	}
	w.Header().Set("Content-Type", "application/x-x509-ca-cert")
	w.Header().Set("Content-Disposition", `attachment; filename="mirante-ca.crt"`)
	w.Write(c.Raw)
}

// caHelper answers plain HTTP on the next port: only the authority's files (a tablet that does not trust it yet
// cannot open the HTTPS address), and a redirect to HTTPS for everything else.
func caHelper(ctx context.Context, listen string) {
	host, port, _ := net.SplitHostPort(listen)
	p, _ := strconv.Atoi(port)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /mirante-ca.mobileconfig", caProfile)
	mux.HandleFunc("GET /mirante-ca.crt", caCert)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "https://"+net.JoinHostPort(strings.Split(r.Host, ":")[0], port)+"/", http.StatusFound)
	})
	hs := &http.Server{Addr: net.JoinHostPort(host, strconv.Itoa(p+1)), Handler: headers(mux), ReadHeaderTimeout: 10 * time.Second}
	go func() { <-ctx.Done(); _ = hs.Close() }()
	if err := hs.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Printf("porta do certificado: %v", err)
	}
}

func headers(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data: https://i.scdn.co; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'self'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func fail(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}

func readJSON(w http.ResponseWriter, r *http.Request, limit int64, v any) bool {
	body := http.MaxBytesReader(w, r.Body, limit)
	if err := json.NewDecoder(body).Decode(v); err != nil {
		fail(w, http.StatusBadRequest, "pedido inválido")
		return false
	}
	// read to the end: only then does the server notice when the client hangs up (a hook answered in the terminal)
	_, _ = io.Copy(io.Discard, body)
	return true
}

// ---------- auth ----------

// sameOrigin blocks requests made by other sites: changes need our own header (which forces a CORS check we
// never pass) and, when the browser sends one, an Origin equal to this host.
func sameOrigin(r *http.Request) bool {
	if r.Method == http.MethodGet {
		return true
	}
	if r.Header.Get("X-Mirante") != "1" {
		return false
	}
	o := r.Header.Get("Origin")
	if o == "" {
		return true
	}
	host := r.Host
	if fh := r.Header.Get("X-Forwarded-Host"); fh != "" {
		host = fh
	}
	return o == "https://"+host || o == "http://"+host
}

func (s *srv) device(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !sameOrigin(r) {
			fail(w, http.StatusForbidden, "origem recusada")
			return
		}
		c, err := r.Cookie(cookieName)
		if err != nil || c.Value == "" {
			fail(w, http.StatusUnauthorized, "parear")
			return
		}
		hash := hashToken(c.Value)
		s.h.mu.Lock()
		ok := false
		for i := range s.h.stored.Devices {
			d := &s.h.stored.Devices[i]
			if subtle.ConstantTimeCompare([]byte(d.TokenSHA256), []byte(hash)) == 1 {
				ok = true
				d.SeenAt = time.Now().UnixMilli()
			}
		}
		s.h.mu.Unlock()
		if !ok {
			fail(w, http.StatusUnauthorized, "parear")
			return
		}
		if r.Method != http.MethodGet && s.h.cfg.InternetReadOnly && fromInternet(r) {
			fail(w, http.StatusForbidden, "pela internet o painel está só para ver: responda pelo Tailscale ou em casa")
			return
		}
		next(w, r)
	}
}

type ctxKey struct{}

func (s *srv) agent(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tok, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !ok || tok == "" {
			fail(w, http.StatusUnauthorized, "token")
			return
		}
		hash := hashToken(tok)
		for _, a := range s.h.cfg.Agents {
			if subtle.ConstantTimeCompare([]byte(a.TokenSHA256), []byte(hash)) == 1 {
				next(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, a.ID)))
				return
			}
		}
		fail(w, http.StatusUnauthorized, "token")
	}
}

func agentID(r *http.Request) string { id, _ := r.Context().Value(ctxKey{}).(string); return id }

func (s *srv) pair(w http.ResponseWriter, r *http.Request) {
	if !sameOrigin(r) {
		fail(w, http.StatusForbidden, "origem recusada")
		return
	}
	s.pairMu.Lock()
	now := time.Now()
	recent := s.pairTry[:0]
	for _, t := range s.pairTry {
		if now.Sub(t) < time.Minute {
			recent = append(recent, t)
		}
	}
	s.pairTry = append(recent, now)
	tooMany := len(s.pairTry) > 5
	s.pairMu.Unlock()
	if tooMany {
		fail(w, http.StatusTooManyRequests, "muitas tentativas: espere um minuto")
		return
	}
	var in struct{ Code, Name string }
	if !readJSON(w, r, 4096, &in) {
		return
	}
	code := strings.ToLower(strings.NewReplacer("-", "", " ", "").Replace(in.Code))
	var pf pairFile
	b, err := os.ReadFile(pairPath())
	if err == nil {
		err = json.Unmarshal(b, &pf)
	}
	if err != nil || pf.Expires < now.UnixMilli() || subtle.ConstantTimeCompare([]byte(pf.CodeSHA256), []byte(hashToken(code))) != 1 {
		fail(w, http.StatusForbidden, "código inválido ou vencido")
		return
	}
	if fromInternet(r) && !pf.Internet {
		fail(w, http.StatusForbidden, "este código só vale pelo Tailscale ou pela rede de casa: gere um código \"pela internet\" na página de configuração")
		return
	}
	_ = os.Remove(pairPath()) // one use only
	tok := randToken(32)
	name := strings.TrimSpace(in.Name)
	if name == "" || len(name) > 40 {
		name = "iPad"
	}
	s.h.mu.Lock()
	s.h.stored.Devices = append(s.h.stored.Devices, Device{Name: name, TokenSHA256: hashToken(tok), CreatedAt: now.UnixMilli(), SeenAt: now.UnixMilli()})
	s.h.mu.Unlock()
	s.h.saveStored()
	http.SetCookie(w, &http.Cookie{Name: cookieName, Value: tok, Path: "/", HttpOnly: true, Secure: s.h.cfg.SecureCookie,
		SameSite: http.SameSiteStrictMode, MaxAge: 400 * 24 * 3600})
	log.Printf("aparelho pareado: %s", name)
	writeJSON(w, 200, map[string]bool{"ok": true})
}

// ---------- page ----------

func (s *srv) state(w http.ResponseWriter, r *http.Request) { writeJSON(w, 200, s.h.snapshot()) }

func (s *srv) stream(w http.ResponseWriter, r *http.Request) {
	fl, ok := w.(http.Flusher)
	if !ok {
		fail(w, 500, "sem streaming")
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("X-Accel-Buffering", "no")
	ch := s.h.subscribe()
	defer s.h.unsubscribe(ch)
	send := func(b []byte) bool {
		if _, err := w.Write(append(append([]byte("data: "), b...), '\n', '\n')); err != nil {
			return false
		}
		fl.Flush()
		return true
	}
	if !send(s.h.snapshotJSON()) {
		return
	}
	ping := time.NewTicker(20 * time.Second)
	defer ping.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case b := <-ch:
			if !send(b) {
				return
			}
		case <-ping.C:
			if c, err := r.Cookie(cookieName); err != nil || !s.h.hasDevice(hashToken(c.Value)) {
				return // the tablet was removed
			}
			if _, err := w.Write([]byte(": ping\n\n")); err != nil {
				return
			}
			fl.Flush()
		}
	}
}

func (s *srv) decide(w http.ResponseWriter, r *http.Request) {
	var in model.ApprovalAnswer
	if !readJSON(w, r, 1024, &in) {
		return
	}
	if in.Decision != "allow" && in.Decision != "deny" {
		fail(w, 400, "decisão inválida")
		return
	}
	if in.Always != 0 && (in.Decision != "allow" || !s.h.offersAlways(r.PathValue("id"), in.Always)) {
		fail(w, 400, "essa opção de sempre permitir não foi oferecida")
		return
	}
	if !s.h.decide(r.PathValue("id"), in) {
		fail(w, 410, "esse pedido já foi respondido ou expirou")
		return
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func (s *srv) online(id string) bool {
	s.h.mu.Lock()
	defer s.h.mu.Unlock()
	m := s.h.machines[id]
	return m != nil && time.Since(m.seen) < 15*time.Second
}

func (s *srv) fire(w http.ResponseWriter, r *http.Request) {
	mid, bid := r.PathValue("machine"), r.PathValue("button")
	s.h.mu.Lock()
	var cmd *model.Command
	if m := s.h.machines[mid]; m != nil {
		for _, b := range m.rep.Deck {
			if b.ID == bid {
				cmd = &model.Command{Type: "deck", Button: bid}
			}
		}
	}
	for _, c := range s.h.stored.Custom {
		if c.ID == bid && c.Machine == mid {
			cmd = &model.Command{Type: "custom", Kind: c.Kind, Value: c.Value}
		}
	}
	s.h.mu.Unlock()
	if cmd == nil {
		fail(w, 404, "botão não encontrado")
		return
	}
	if !s.h.enqueue(mid, *cmd) {
		fail(w, 503, "computador desligado ou sem conexão")
		return
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func validCustom(c Custom) bool {
	switch c.Kind {
	case "app":
		return model.ValidApp(c.Value)
	case "url":
		return model.ValidURL(c.Value)
	case "keys":
		_, ok := model.ParseKeys(c.Value)
		return ok
	}
	return false
}

func (s *srv) addCustom(w http.ResponseWriter, r *http.Request) {
	var c Custom
	if !readJSON(w, r, 4096, &c) {
		return
	}
	c.Label = strings.TrimSpace(c.Label)
	if c.Label == "" || len([]rune(c.Label)) > 24 || len(c.Icon) > 40 || len(c.Tab) > 20 || !validCustom(c) {
		fail(w, 400, "botão inválido: só apps, endereços http(s) ou atalhos de teclado")
		return
	}
	s.h.mu.Lock()
	if s.h.machines[c.Machine] == nil {
		s.h.mu.Unlock()
		fail(w, 400, "computador desconhecido")
		return
	}
	c.ID = "c" + randToken(6)
	s.h.stored.Custom = append(s.h.stored.Custom, c)
	s.h.mu.Unlock()
	s.h.saveStored()
	s.h.changed()
	writeJSON(w, 200, c)
}

func (s *srv) delCustom(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	s.h.mu.Lock()
	kept := s.h.stored.Custom[:0]
	for _, c := range s.h.stored.Custom {
		if c.ID != id {
			kept = append(kept, c)
		}
	}
	s.h.stored.Custom = kept
	s.h.mu.Unlock()
	s.h.saveStored()
	s.h.changed()
	writeJSON(w, 200, map[string]bool{"ok": true})
}

// linksMachine is the computer that opens links: the configured one, else the first macOS one online.
func (s *srv) linksMachine() string {
	s.h.mu.Lock()
	defer s.h.mu.Unlock()
	if id := s.h.cfg.LinksMachine; id != "" {
		return id
	}
	for _, a := range s.h.cfg.Agents {
		if m := s.h.machines[a.ID]; m.rep.Machine.OS == "darwin" && time.Since(m.seen) < 15*time.Second {
			return a.ID
		}
	}
	return ""
}

var meetingActions = map[string]bool{"mic": true, "cam": true, "hand": true, "leave": true, "sysmute": true}

func (s *srv) meeting(w http.ResponseWriter, r *http.Request) {
	a := r.PathValue("action")
	if a == "join" {
		var in struct{ Event string }
		if !readJSON(w, r, 4096, &in) {
			return
		}
		link := ""
		s.h.mu.Lock()
		for _, e := range s.h.events {
			if e.ID == in.Event {
				link = e.Link
			}
		}
		s.h.mu.Unlock()
		if !model.ValidMeetingURL(link) {
			fail(w, 400, "esse evento não tem link de reunião")
			return
		}
		if id := s.linksMachine(); id == "" || !s.h.enqueue(id, model.Command{Type: "open", Value: link}) {
			fail(w, 503, "nenhum computador disponível para abrir a reunião")
			return
		}
		writeJSON(w, 200, map[string]bool{"ok": true})
		return
	}
	if !meetingActions[a] {
		fail(w, 400, "ação inválida")
		return
	}
	s.h.mu.Lock()
	target := ""
	for _, ag := range s.h.cfg.Agents {
		if m := s.h.machines[ag.ID]; m.rep.Meeting != nil && time.Since(m.seen) < 15*time.Second {
			target = ag.ID
			break
		}
	}
	s.h.mu.Unlock()
	if target == "" || !s.h.enqueue(target, model.Command{Type: "meeting", Action: a}) {
		fail(w, 409, "nenhuma reunião aberta")
		return
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func (s *srv) move(w http.ResponseWriter, r *http.Request) {
	var in struct{ List string }
	if !readJSON(w, r, 4096, &in) {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	if err := s.h.moveCard(ctx, r.PathValue("id"), in.List); err != nil {
		fail(w, 400, err.Error())
		return
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func (s *srv) openCard(w http.ResponseWriter, r *http.Request) {
	u := s.h.cardURL(r.PathValue("id"))
	if !strings.HasPrefix(u, "https://trello.com/") || !model.ValidURL(u) {
		fail(w, 404, "cartão não encontrado")
		return
	}
	if id := s.linksMachine(); id == "" || !s.h.enqueue(id, model.Command{Type: "open", Value: u}) {
		fail(w, 503, "nenhum computador disponível")
		return
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}

// openService opens a CI run on the computer. The address comes from what the agent reported, never from the iPad.
func (s *srv) openService(w http.ResponseWriter, r *http.Request) {
	var in struct{ Key string }
	if !readJSON(w, r, 4096, &in) {
		return
	}
	u := ""
	for _, sv := range s.h.snapshot().Services {
		if sv.Key == in.Key {
			u = sv.URL
		}
	}
	if !strings.HasPrefix(u, "https://github.com/") || !model.ValidURL(u) {
		fail(w, 404, "esse serviço não tem endereço para abrir no computador")
		return
	}
	if id := s.linksMachine(); id == "" || !s.h.enqueue(id, model.Command{Type: "open", Value: u}) {
		fail(w, 503, "nenhum computador disponível")
		return
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}

// focusSession asks the computer running a session to bring its window forward. Only a session the computer itself
// reported can be named.
func (s *srv) focusSession(w http.ResponseWriter, r *http.Request) {
	var in struct{ Session string }
	if !readJSON(w, r, 4096, &in) {
		return
	}
	target, kind, value := "", "", in.Session
	s.h.mu.Lock()
	for _, a := range s.h.cfg.Agents {
		m := s.h.machines[a.ID]
		if time.Since(m.seen) > 15*time.Second || in.Session == "" {
			continue
		}
		for _, ss := range m.rep.Sessions {
			if ss.ID == in.Session {
				target, kind = a.ID, ss.Tool
			}
		}
		if target == "" {
			if k, v, ok := s.h.hookTarget(a.ID, in.Session); ok {
				target, kind, value = a.ID, k, v
			}
		}
	}
	s.h.mu.Unlock()
	if target == "" {
		fail(w, 404, "essa sessão não está aberta em nenhum computador")
		return
	}
	if !s.h.enqueue(target, model.Command{Type: "focus", Kind: kind, Value: value}) {
		fail(w, 503, "o computador não está conectado")
		return
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}

// ---------- agents ----------

func (s *srv) report(w http.ResponseWriter, r *http.Request) {
	var rep model.Report
	if !readJSON(w, r, 2<<20, &rep) {
		return
	}
	s.h.report(agentID(r), rep)
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func (s *srv) commands(w http.ResponseWriter, r *http.Request) {
	q := s.h.take(r.Context(), agentID(r))
	if q == nil {
		q = []model.Command{}
	}
	writeJSON(w, 200, q)
}

func (s *srv) results(w http.ResponseWriter, r *http.Request) {
	var res model.CommandResult
	if !readJSON(w, r, 4096, &res) {
		return
	}
	if len(res.Msg) > 200 {
		res.Msg = res.Msg[:200]
	}
	s.h.notice(res.Msg, res.OK)
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func (s *srv) approval(w http.ResponseWriter, r *http.Request) {
	var req model.ApprovalRequest
	if !readJSON(w, r, 1<<20, &req) {
		return
	}
	if req.Tool != "claude" && req.Tool != "codex" {
		fail(w, 400, "ferramenta inválida")
		return
	}
	if len(req.Said) > 2000 {
		req.Said = req.Said[:2000] + "…"
	}
	if len(req.Always) > 6 {
		req.Always = req.Always[:6]
	}
	for i, a := range req.Always {
		req.Always[i] = clip(a, 300)
	}
	writeJSON(w, 200, s.h.ask(r.Context(), agentID(r), req))
}
