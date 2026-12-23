package server

import (
	"context"
	"encoding/json"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/ArturParanayba/mirante/internal/model"
	"github.com/ArturParanayba/mirante/web"
)

const histLen = 60 // 2 minutes of 2-second samples

type machine struct {
	cfg    AgentCfg
	rep    model.Report
	seen   time.Time
	cpu    []float64
	rx, tx []float64
	queue  []model.Command
	wake   chan struct{}
}

type pending struct {
	view   ApprovalView
	answer chan model.ApprovalAnswer
}

// ApprovalView is one permission request as the iPad sees it.
type ApprovalView struct {
	ID        string          `json:"id"`
	Tool      string          `json:"tool"`
	App       string          `json:"app"`
	Machine   string          `json:"machine"`
	MachineID string          `json:"machineId"`
	Session   string          `json:"session"`
	Project   string          `json:"project"`
	Cwd       string          `json:"cwd"`
	Kind      string          `json:"kind"`
	Cmd       string          `json:"cmd"`
	Input     json.RawMessage `json:"input"`
	Said      string          `json:"said"`
	Always    []string        `json:"always,omitempty"` // "always allow" choices offered by the AI tool
	CreatedAt int64           `json:"createdAt"`
	ExpiresAt int64           `json:"expiresAt"`
}

// Hub holds everything the page shows and pushes a fresh snapshot to every open page when something changes.
type Hub struct {
	hookSess  map[string]*hookSess
	questions map[string]question
	mu        sync.Mutex
	cfg       *Config
	stored    *Stored
	machines  map[string]*machine
	approvals map[string]*pending
	events    []Event
	calErr    map[string]string
	board     *Board
	boardErr  string
	subs      map[chan []byte]struct{}
	dirty     chan struct{}
	trelloNow chan struct{}
	saveAt    time.Time
	weather   *Weather
	checks    map[string]*checkState
	layout    model.Layout
	layoutAt  time.Time
	ext       map[string]model.ExtStatus
}

func NewHub(cfg *Config) *Hub {
	h := &Hub{cfg: cfg, stored: loadStored(), machines: map[string]*machine{}, approvals: map[string]*pending{},
		calErr: map[string]string{}, checks: map[string]*checkState{}, subs: map[chan []byte]struct{}{}, dirty: make(chan struct{}, 1), trelloNow: make(chan struct{}, 1),
		hookSess: map[string]*hookSess{}, questions: map[string]question{}, layout: LoadLayout(), layoutAt: layoutMod(), ext: map[string]model.ExtStatus{}}
	for _, a := range cfg.Agents {
		h.machines[a.ID] = &machine{cfg: a, wake: make(chan struct{}, 1)}
	}
	h.applyRevokes()
	return h
}

func (h *Hub) changed() {
	select {
	case h.dirty <- struct{}{}:
	default:
	}
}

// broadcast sends at most four snapshots a second.
func (h *Hub) broadcast(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-h.dirty:
		}
		b := h.snapshotJSON()
		h.mu.Lock()
		for ch := range h.subs {
			select {
			case ch <- b:
			default: // a slow page skips this one and gets the next
			}
		}
		h.mu.Unlock()
		time.Sleep(250 * time.Millisecond)
	}
}

func (h *Hub) subscribe() chan []byte {
	ch := make(chan []byte, 4)
	h.mu.Lock()
	h.subs[ch] = struct{}{}
	h.mu.Unlock()
	return ch
}

func (h *Hub) unsubscribe(ch chan []byte) {
	h.mu.Lock()
	delete(h.subs, ch)
	h.mu.Unlock()
}

// notice sends a short message (a command result) to every page.
func (h *Hub) notice(msg string, ok bool) {
	b, _ := json.Marshal(map[string]any{"notice": msg, "ok": ok})
	h.mu.Lock()
	for ch := range h.subs {
		select {
		case ch <- b:
		default:
		}
	}
	h.mu.Unlock()
}

func push(s []float64, v float64) []float64 {
	s = append(s, v)
	if len(s) > histLen {
		s = s[len(s)-histLen:]
	}
	return s
}

func (h *Hub) report(id string, r model.Report) {
	h.mu.Lock()
	m := h.machines[id]
	m.rep, m.seen = r, time.Now()
	m.cpu, m.rx, m.tx = push(m.cpu, r.Machine.CPU), push(m.rx, r.Machine.NetRx), push(m.tx, r.Machine.NetTx)
	for _, l := range r.Limits {
		k := l.Tool + "/" + l.Key
		hist := h.stored.LimitHist[k]
		start := l.ResetsAt - l.WindowSec*1000
		kept := hist[:0]
		for _, p := range hist {
			if p.At >= start {
				kept = append(kept, p)
			}
		}
		if n := len(kept); n == 0 || kept[n-1].Used != l.Used || l.At-kept[n-1].At > 15*60*1000 {
			kept = append(kept, LimitPt{At: l.At, Used: l.Used})
		}
		h.stored.LimitHist[k] = kept
	}
	save := time.Since(h.saveAt) > 5*time.Minute
	if save {
		h.saveAt = time.Now()
	}
	h.mu.Unlock()
	if save {
		h.saveStored()
	}
	h.changed()
}

func (h *Hub) saveStored() {
	h.mu.Lock()
	b, _ := json.Marshal(h.stored)
	h.mu.Unlock()
	var copy Stored
	_ = json.Unmarshal(b, &copy)
	_ = copy.save()
}

// ---------- commands to agents ----------

func (h *Hub) enqueue(machineID string, c model.Command) bool {
	h.mu.Lock()
	m := h.machines[machineID]
	if m == nil || time.Since(m.seen) > 15*time.Second {
		h.mu.Unlock()
		return false
	}
	c.ID = randToken(8)
	m.queue = append(m.queue, c)
	h.mu.Unlock()
	select {
	case m.wake <- struct{}{}:
	default:
	}
	return true
}

func (h *Hub) take(ctx context.Context, machineID string) []model.Command {
	h.mu.Lock()
	m := h.machines[machineID]
	h.mu.Unlock()
	t := time.NewTimer(25 * time.Second)
	defer t.Stop()
	for {
		h.mu.Lock()
		if len(m.queue) > 0 {
			q := m.queue
			m.queue = nil
			h.mu.Unlock()
			return q
		}
		h.mu.Unlock()
		select {
		case <-ctx.Done():
			return nil
		case <-t.C:
			return nil
		case <-m.wake:
		}
	}
}

// ---------- approvals ----------

func summary(tool string, in json.RawMessage) (kind, cmd string) {
	var m map[string]any
	_ = json.Unmarshal(in, &m)
	str := func(k string) string { s, _ := m[k].(string); return s }
	kind = tool
	switch {
	case m["command"] != nil:
		switch c := m["command"].(type) {
		case string:
			cmd = c
		case []any:
			parts := make([]string, 0, len(c))
			for _, p := range c {
				if s, ok := p.(string); ok {
					parts = append(parts, s)
				}
			}
			cmd = strings.Join(parts, " ")
			if len(parts) >= 3 && (parts[0] == "bash" || parts[0] == "zsh" || parts[0] == "sh") && parts[1] == "-lc" {
				cmd = parts[2]
			}
		}
	case str("file_path") != "":
		cmd = str("file_path")
	case str("url") != "":
		cmd = str("url")
	case str("pattern") != "":
		cmd = str("pattern")
	default:
		b, _ := json.Marshal(m)
		cmd = string(b)
	}
	if len(cmd) > 600 {
		cmd = cmd[:600] + "…"
	}
	return
}

// ask shows a request on the iPad and waits for the answer, the timeout or the hook going away.
func (h *Hub) ask(ctx context.Context, machineID string, req model.ApprovalRequest) model.ApprovalAnswer {
	timeout := h.cfg.ApprovalTimeoutSec
	if req.TimeoutSec > 0 && req.TimeoutSec < timeout {
		timeout = req.TimeoutSec
	}
	now := time.Now()
	app := map[string]string{"claude": "Claude Code", "codex": "Codex"}[req.Tool]
	kind, cmd := summary(req.ToolName, req.Input)
	if req.Tool == "codex" && (kind == "" || kind == "Bash" || kind == "shell") {
		kind = "Comando"
	}
	h.mu.Lock()
	m := h.machines[machineID]
	p := &pending{answer: make(chan model.ApprovalAnswer, 1), view: ApprovalView{
		ID: randToken(10), Tool: req.Tool, App: app, Machine: m.cfg.Name, MachineID: machineID, Session: req.Session,
		Project: filepath.Base(req.Cwd), Cwd: req.Cwd, Kind: kind, Cmd: cmd, Input: req.Input, Said: req.Said, Always: req.Always,
		CreatedAt: now.UnixMilli(), ExpiresAt: now.Add(time.Duration(timeout) * time.Second).UnixMilli(),
	}}
	h.approvals[p.view.ID] = p
	h.mu.Unlock()
	h.changed()
	defer func() {
		h.mu.Lock()
		delete(h.approvals, p.view.ID)
		h.mu.Unlock()
		h.changed()
	}()
	t := time.NewTimer(time.Duration(timeout) * time.Second)
	defer t.Stop()
	select {
	case d := <-p.answer:
		return d
	case <-t.C:
		return model.ApprovalAnswer{}
	case <-ctx.Done():
		return model.ApprovalAnswer{}
	}
}

// offersAlways tells whether the pending request offered "always allow" choice n (1-based).
func (h *Hub) offersAlways(id string, n int) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	p := h.approvals[id]
	return p != nil && n >= 1 && n <= len(p.view.Always)
}

func (h *Hub) decide(id string, ans model.ApprovalAnswer) bool {
	h.mu.Lock()
	p := h.approvals[id]
	h.mu.Unlock()
	if p == nil {
		return false
	}
	select {
	case p.answer <- ans:
		return true
	default:
		return false
	}
}

// ---------- snapshot ----------

type MachineView struct {
	model.Machine
	MachineID string    `json:"machineId"`
	Online    bool      `json:"online"`
	SeenAt    int64     `json:"seenAt"`
	Hist      []float64 `json:"hist"`
	Rx        []float64 `json:"rx"`
	Tx        []float64 `json:"tx"`
}

type LimitView struct {
	model.Limit
	Hist []LimitPt `json:"hist"`
}

type DeckView struct {
	model.Button
	Machine string `json:"machine"`
	PC      string `json:"pc"`
	Custom  bool   `json:"custom,omitempty"`
}

type MeetingView struct {
	model.Meeting
	Machine string `json:"machine"`
	PC      string `json:"pc"`
}

type Snapshot struct {
	Now       int64             `json:"now"`
	App       string            `json:"app"` // fingerprint of the tablet page: a change means the server was updated
	Machines  []MachineView     `json:"machines"`
	Sessions  []model.Session   `json:"sessions"`
	Approvals []ApprovalView    `json:"approvals"`
	Limits    []LimitView       `json:"limits"`
	Calendars []CalendarView    `json:"calendars"`
	Events    []Event           `json:"events"`
	Meeting   *MeetingView      `json:"meeting"`
	Deck      []DeckView        `json:"deck"`
	Apps      []string          `json:"apps"`
	Board     *Board            `json:"board"`
	Errors    []string          `json:"errors"`
	Weather   *Weather          `json:"weather"`
	Services  []ServiceView     `json:"services"`
	Layout    model.Layout      `json:"layout"`
	GitHub    *model.GitHub     `json:"github"`
	Values    map[string]Value  `json:"values"`
	Notes     map[string]Note   `json:"notes"`
	Favs      []string          `json:"favs"`
	Status    []model.ExtStatus `json:"status"`
	Music     *MusicView        `json:"music"`
	Batteries []BatteryView     `json:"batteries"`
}

type BatteryView struct {
	model.Battery
	Machine string `json:"machine"`
	PC      string `json:"pc"`
}

type MusicView struct {
	model.Music
	Machine string `json:"machine"`
	PC      string `json:"pc"`
}

type ServiceView struct {
	model.Service
	Key string `json:"key"` // unique: machine:id for an agent's, the id for the server's
	PC  string `json:"pc,omitempty"`
}

type CalendarView struct {
	Name  string `json:"name"`
	Color string `json:"color"`
}

func (h *Hub) snapshotJSON() []byte {
	b, _ := json.Marshal(h.snapshot())
	return b
}

func (h *Hub) snapshot() Snapshot {
	h.mu.Lock()
	defer h.mu.Unlock()
	now := time.Now()
	s := Snapshot{Now: now.UnixMilli(), Batteries: []BatteryView{}, App: web.Build, Sessions: []model.Session{}, Approvals: []ApprovalView{}, Limits: []LimitView{},
		Events: h.events, Deck: []DeckView{}, Apps: []string{}, Board: h.board, Errors: []string{}, Weather: h.weather, Services: []ServiceView{}, Layout: h.layout, Values: make(map[string]Value, len(h.stored.Values))}
	for k, v := range h.stored.Values {
		s.Values[k] = v
	}
	s.Favs = append([]string{}, h.stored.Favs...)
	s.Notes = make(map[string]Note, len(h.stored.Notes))
	for k, v := range h.stored.Notes {
		s.Notes[k] = v
	}
	s.Status = h.extList()
	if s.Events == nil {
		s.Events = []Event{}
	}
	waiting := map[string]bool{}
	for _, p := range h.approvals {
		s.Approvals = append(s.Approvals, p.view)
		waiting[p.view.Session] = true
	}
	sort.Slice(s.Approvals, func(i, j int) bool { return s.Approvals[i].CreatedAt < s.Approvals[j].CreatedAt })
	limits := map[string]model.Limit{}
	appSeen := map[string]bool{}
	for _, a := range h.cfg.Agents {
		m := h.machines[a.ID]
		online := !m.seen.IsZero() && now.Sub(m.seen) < 10*time.Second
		mv := MachineView{Machine: m.rep.Machine, MachineID: a.ID, Online: online, SeenAt: m.seen.UnixMilli(), Hist: m.cpu, Rx: m.rx, Tx: m.tx}
		mv.Name = a.Name
		if m.seen.IsZero() {
			mv.SeenAt = 0
		}
		s.Machines = append(s.Machines, mv)
		if !online {
			continue
		}
		for _, ss := range append(m.rep.Sessions, h.hookSessions(a.ID, now)...) {
			ss.Machine = a.Name
			if waiting[ss.ID] {
				ss.Status = "wait"
			}
			if q, ok := h.questions[ss.ID]; ok {
				if ss.Status == "wait" && now.Sub(q.at) < time.Hour {
					ss.Question, ss.Options = q.text, q.options
				} else if ss.Status != "wait" {
					delete(h.questions, ss.ID)
				}
			}
			s.Sessions = append(s.Sessions, ss)
		}
		for _, l := range m.rep.Limits {
			k := l.Tool + "/" + l.Key
			if old, ok := limits[k]; !ok || l.At > old.At {
				limits[k] = l
			}
		}
		if mu := m.rep.Music; mu != nil && (s.Music == nil || mu.State == "playing" && s.Music.State != "playing" || mu.State == s.Music.State && mu.At > s.Music.At) {
			s.Music = &MusicView{Music: *mu, Machine: a.ID, PC: a.Name}
		}
		for _, b := range m.rep.Batteries {
			s.Batteries = append(s.Batteries, BatteryView{Battery: b, Machine: a.ID, PC: a.Name})
		}
		if g := m.rep.GitHub; g != nil && (s.GitHub == nil || g.At > s.GitHub.At) {
			s.GitHub = g
		}
		if m.rep.Meeting != nil && s.Meeting == nil {
			s.Meeting = &MeetingView{Meeting: *m.rep.Meeting, Machine: a.ID, PC: a.Name}
		}
		for _, b := range m.rep.Deck {
			s.Deck = append(s.Deck, DeckView{Button: b, Machine: a.ID, PC: a.Name})
		}
		for _, sv := range m.rep.Services {
			s.Services = append(s.Services, ServiceView{Service: sv, Key: a.ID + ":" + sv.ID, PC: a.Name})
		}
		for _, ap := range m.rep.Apps {
			if !appSeen[ap] {
				appSeen[ap] = true
				s.Apps = append(s.Apps, ap)
			}
		}
	}
	for _, c := range h.cfg.Checks {
		if st := h.checks[c.Name]; st != nil {
			s.Services = append(s.Services, ServiceView{Service: st.svc, Key: st.svc.ID})
		}
	}
	for _, c := range h.stored.Custom {
		name := c.Machine
		if m := h.machines[c.Machine]; m != nil {
			name = m.cfg.Name
		}
		s.Deck = append(s.Deck, DeckView{Button: model.Button{ID: c.ID, Tab: c.Tab, Label: c.Label, Icon: c.Icon, Color: "#e8eaee",
			Kind: c.Kind, Detail: c.Value}, Machine: c.Machine, PC: name, Custom: true})
	}
	sort.Strings(s.Apps)
	keys := make([]string, 0, len(limits))
	for k := range limits {
		keys = append(keys, k)
	}
	order := func(k string) int {
		switch {
		case strings.HasPrefix(k, "claude/session"):
			return 0
		case strings.HasPrefix(k, "claude/weekly_all"):
			return 1
		case strings.HasPrefix(k, "claude/"):
			return 2
		case strings.HasPrefix(k, "codex/5h"):
			return 3
		default:
			return 4
		}
	}
	sort.Slice(keys, func(i, j int) bool {
		if order(keys[i]) != order(keys[j]) {
			return order(keys[i]) < order(keys[j])
		}
		return keys[i] < keys[j]
	})
	for _, k := range keys {
		s.Limits = append(s.Limits, LimitView{Limit: limits[k], Hist: h.stored.LimitHist[k]})
	}
	for _, c := range h.cfg.Calendars {
		s.Calendars = append(s.Calendars, CalendarView{Name: c.Name, Color: c.Color})
		if e := h.calErr[c.Name]; e != "" {
			s.Errors = append(s.Errors, "Agenda "+c.Name+": "+e)
		}
	}
	if h.boardErr != "" {
		s.Errors = append(s.Errors, "Trello: "+h.boardErr)
	}
	if s.Machines == nil {
		s.Machines = []MachineView{}
	}
	if s.Calendars == nil {
		s.Calendars = []CalendarView{}
	}
	return s
}
