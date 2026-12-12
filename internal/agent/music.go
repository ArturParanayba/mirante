package agent

import (
	"context"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/ArturParanayba/mirante/internal/model"
)

// What Spotify or Music is playing, every 5 seconds, when "music" is on in the config. A player is asked only while
// it is open, so nothing is started; the first time, the Mac asks for permission to control it (Automação).
const spotifyNow = `tell application "Spotify"
	if player state is stopped then return ""
	set t to current track
	return (player state as text) & tab & (name of t) & tab & (artist of t) & tab & (album of t) & tab & (artwork url of t) & tab & (player position as text) & tab & ((duration of t) / 1000 as text)
end tell`

const musicNow = `tell application "Music"
	if player state is stopped then return ""
	set t to current track
	return (player state as text) & tab & (name of t) & tab & (artist of t) & tab & (album of t) & tab & "" & tab & (player position as text) & tab & (duration of t as text)
end tell`

func (a *Agent) musicLoop(ctx context.Context) {
	if runtime.GOOS != "darwin" || !a.cfg.Music {
		return
	}
	for {
		m := nowPlaying(ctx)
		a.mu.Lock()
		a.music = m
		a.mu.Unlock()
		select {
		case <-ctx.Done():
			return
		case <-time.After(5 * time.Second):
		}
	}
}

func running(app string) bool { return exec.Command("/usr/bin/pgrep", "-xq", app).Run() == nil }

func nowPlaying(ctx context.Context) *model.Music {
	for _, p := range []struct{ proc, name, script string }{{"Spotify", "Spotify", spotifyNow}, {"Music", "Música", musicNow}} {
		if !running(p.proc) {
			continue
		}
		out, err := osaOut(ctx, p.script)
		if err != nil {
			if strings.Contains(err.Error(), "-1743") {
				notePerm(p.proc)
			}
			continue
		}
		if m := parseNowPlaying(p.name, out); m != nil {
			return m
		}
	}
	return nil
}

func parseNowPlaying(app, out string) *model.Music {
	f := strings.Split(out, "\t")
	if len(f) < 7 || f[1] == "" {
		return nil
	}
	num := func(s string) float64 {
		v, _ := strconv.ParseFloat(strings.Replace(strings.TrimSpace(s), ",", ".", 1), 64)
		return v
	}
	m := &model.Music{App: app, State: "paused", Track: clip(f[1], 120), Artist: clip(f[2], 120), Album: clip(f[3], 120), Pos: num(f[5]), Dur: num(f[6]), At: time.Now().UnixMilli()}
	if f[0] == "playing" {
		m.State = "playing"
	}
	if strings.HasPrefix(f[4], "https://i.scdn.co/image/") && len(f[4]) < 200 {
		m.Art = f[4]
	}
	return m
}
