// Package agent is the collector that runs on each computer: it reports metrics, sessions, limits and the open
// meeting to the server, and runs the deck buttons the server relays from the iPad.
package agent

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/ArturParanayba/mirante/internal/model"
)

// Version is set at build time (-ldflags "-X github.com/ArturParanayba/mirante/internal/agent.Version=v1.2.3").
var Version = "dev"

type Agent struct {
	cfg       *Config
	http      *http.Client
	poll      *http.Client
	met       *metrics
	claude    *claudeReader
	meet      meetingWatch
	mu        sync.Mutex
	limits    map[string][]model.Limit
	codex     []model.Session
	codexAt   time.Time
	apps      []string
	appsAt    time.Time
	services  []model.Service
	github    *model.GitHub
	music     *model.Music
	batteries []model.Battery
}

func Run(ctx context.Context) error {
	cfg, err := LoadConfig()
	if err != nil {
		return err
	}
	hc, err := cfg.client(15 * time.Second)
	if err != nil {
		return err
	}
	pc, _ := cfg.client(40 * time.Second)
	a := &Agent{cfg: cfg, http: hc, poll: pc, met: newMetrics(cfg), claude: newClaudeReader(), limits: map[string][]model.Limit{}}
	log.Printf("Mirante agent %s → %s", Version, cfg.Server)
	if on(cfg.ClaudeLimits) {
		go a.every(ctx, "claude", 3*time.Minute, func(ctx context.Context) ([]model.Limit, time.Duration, error) { return claudeLimits(ctx) })
	}
	if on(cfg.CodexLimits) {
		go a.every(ctx, "codex", 5*time.Minute, func(ctx context.Context) ([]model.Limit, time.Duration, error) {
			l, err := codexLimits(ctx)
			return l, 0, err
		})
	}
	go a.commands(ctx)
	go a.servicesLoop(ctx)
	go a.githubLoop(ctx)
	go a.musicLoop(ctx)
	go a.batteryLoop(ctx)
	go checkPerms(ctx)
	t := time.NewTicker(2 * time.Second)
	defer t.Stop()
	fails := 0
	for {
		if err := a.send(ctx); err != nil {
			fails++
			if fails == 1 || fails%30 == 0 {
				log.Printf("servidor: %v", err)
			}
		} else {
			if fails > 0 {
				log.Printf("servidor de volta")
			}
			fails = 0
		}
		select {
		case <-ctx.Done():
			return nil
		case <-t.C:
		}
	}
}

func (a *Agent) every(ctx context.Context, name string, period time.Duration, f func(context.Context) ([]model.Limit, time.Duration, error)) {
	for {
		l, wait, err := f(ctx)
		if err != nil {
			if !errors.Is(err, errRetryLater) {
				log.Printf("limites %s: %v", name, err)
			}
		} else {
			a.mu.Lock()
			a.limits[name] = l
			a.mu.Unlock()
		}
		if wait < period {
			wait = period
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}
	}
}

func (a *Agent) report(ctx context.Context) model.Report {
	now := time.Now()
	r := model.Report{Version: Version, Machine: a.met.read(ctx), Deck: a.cfg.buttons()}
	r.Sessions = a.claude.sessions(now)
	if time.Since(a.codexAt) > 6*time.Second {
		a.codex, a.codexAt = codexSessions(ctx, now), now
	}
	r.Sessions = append(r.Sessions, a.codex...)
	a.mu.Lock()
	for _, l := range a.limits {
		r.Limits = append(r.Limits, l...)
	}
	r.Services = a.services
	r.GitHub = a.github
	r.Music = a.music
	r.Batteries = a.batteries
	a.mu.Unlock()
	if runtime.GOOS == "darwin" {
		r.Meeting = a.meet.read(ctx)
		if time.Since(a.appsAt) > time.Minute {
			a.apps, a.appsAt = installedApps(), now
		}
		r.Apps = a.apps
	}
	return r
}

func (a *Agent) post(ctx context.Context, path string, v any) error {
	b, _ := json.Marshal(v)
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(a.cfg.Server, "/")+path, bytes.NewReader(b))
	req.Header.Set("Authorization", "Bearer "+a.cfg.Token)
	req.Header.Set("Content-Type", "application/json")
	res, err := a.http.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(res.Body, 1<<16))
	if res.StatusCode == 401 {
		return errors.New("token recusado pelo servidor")
	}
	if res.StatusCode != 200 {
		return errors.New(res.Status)
	}
	return nil
}

func (a *Agent) send(ctx context.Context) error {
	return a.post(ctx, "/agent/v1/report", a.report(ctx))
}

// commands long-polls the server for buttons pressed on the iPad.
func (a *Agent) commands(ctx context.Context) {
	for ctx.Err() == nil {
		req, _ := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(a.cfg.Server, "/")+"/agent/v1/commands", nil)
		req.Header.Set("Authorization", "Bearer "+a.cfg.Token)
		res, err := a.poll.Do(req)
		if err != nil {
			time.Sleep(5 * time.Second)
			continue
		}
		var cmds []model.Command
		err = json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&cmds)
		res.Body.Close()
		if err != nil || res.StatusCode != 200 {
			time.Sleep(5 * time.Second)
			continue
		}
		for _, c := range cmds {
			go a.exec(ctx, c)
		}
	}
}

func (a *Agent) exec(ctx context.Context, c model.Command) {
	var msg string
	var err error
	switch c.Type {
	case "deck":
		msg, err = a.runButton(ctx, c.Button)
	case "custom":
		msg, err = runCustom(ctx, c.Kind, c.Value)
	case "open":
		if model.ValidMeetingURL(c.Value) || strings.HasPrefix(c.Value, "https://trello.com/") || strings.HasPrefix(c.Value, "https://github.com/") {
			msg, err = "Abrindo no "+hostName(), openURL(ctx, c.Value)
		} else {
			err = errors.New("endereço recusado")
		}
	case "meeting":
		msg, err = a.meet.act(ctx, c.Action)
	case "focus":
		msg, err = a.focusSession(ctx, c.Kind, c.Value)
	case "media":
		if c.Action == "playpause" || c.Action == "next" || c.Action == "prev" {
			err = media(ctx, c.Action)
		} else {
			err = errors.New("ação de mídia recusada")
		}
	default:
		err = errors.New("comando desconhecido")
	}
	res := model.CommandResult{ID: c.ID, OK: err == nil, Msg: msg}
	if err != nil {
		res.Msg = err.Error()
		log.Printf("comando %s: %v", c.Type, err)
		if e := err.Error(); strings.Contains(e, "(1002)") || strings.Contains(e, "-25211") {
			notePerm("accessibility")
		} else if strings.Contains(e, "-1743") {
			notePerm("Google Chrome")
		}
	}
	_ = a.post(ctx, "/agent/v1/results", res)
}

func hostName() string {
	if runtime.GOOS == "darwin" {
		return "Mac"
	}
	return "computador"
}
