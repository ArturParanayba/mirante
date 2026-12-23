package agent

import (
	"bytes"
	"context"
	"encoding/json"
	"encoding/xml"
	"log"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/ArturParanayba/mirante/internal/model"
)

const maxBatteries = 20

// batteryLoop reads the battery of the wireless mouse, keyboard, headphones… connected to this computer. Nothing
// here needs a permission: it is the list the system itself shows (pmset and system_profiler on the Mac, UPower on
// Linux). Only name, kind and level leave the computer, never the Bluetooth address or the serial number.
func (a *Agent) batteryLoop(ctx context.Context) {
	if !on(a.cfg.Batteries) {
		return
	}
	read := upowerBatteries
	if runtime.GOOS == "darwin" {
		read = (&macBatteries{}).read
	}
	failed := false
	for {
		l, err := read(ctx)
		if err != nil && !failed {
			log.Printf("bateria dos periféricos: %v", err)
		}
		failed = err != nil
		if len(l) > maxBatteries {
			l = l[:maxBatteries]
		}
		a.mu.Lock()
		a.batteries = l
		a.mu.Unlock()
		select {
		case <-ctx.Done():
			return
		case <-time.After(30 * time.Second):
		}
	}
}

func outOf(ctx context.Context, timeout time.Duration, name string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Env = append(os.Environ(), "LC_ALL=C")
	return cmd.Output()
}

// macBatteries joins two lists: pmset has every accessory with its level and is instant; system_profiler takes a
// quarter of a second and adds the left, right and case levels of AirPods, so it runs less often.
type macBatteries struct {
	names string
	at    time.Time
	extra []model.Battery
}

func (m *macBatteries) read(ctx context.Context) ([]model.Battery, error) {
	out, err := outOf(ctx, 5*time.Second, "/usr/bin/pmset", "-g", "accps", "-xml")
	if err != nil {
		return nil, err
	}
	l := pmsetBatteries(out)
	if len(l) == 0 { // a pmset without -xml prints the text list
		if out, err = outOf(ctx, 5*time.Second, "/usr/bin/pmset", "-g", "accps"); err == nil {
			l = pmsetText(string(out))
		}
	}
	names := ""
	for _, b := range l {
		names += b.Name + "\n"
	}
	if names != m.names || time.Since(m.at) > 2*time.Minute {
		if out, err := outOf(ctx, 15*time.Second, "/usr/sbin/system_profiler", "SPBluetoothDataType", "-json"); err == nil {
			m.extra = profilerBatteries(out)
		}
		m.names, m.at = names, time.Now()
	}
	return joinBatteries(l, m.extra), nil
}

// joinBatteries completes the first list with the parts and the devices only the second one has.
func joinBatteries(l, extra []model.Battery) []model.Battery {
	for _, x := range extra {
		found := false
		for i := range l {
			if l[i].Name != x.Name {
				continue
			}
			found = true
			if len(l[i].Parts) == 0 && len(x.Parts) > 0 {
				l[i].Parts, l[i].Level = x.Parts, x.Level
			}
			if l[i].Kind == "other" {
				l[i].Kind = x.Kind
			}
		}
		if !found {
			l = append(l, x)
		}
	}
	return l
}

// plistDicts reads the flat dictionaries of a stream of property lists; nested values are left out.
func plistDicts(b []byte) []map[string]string {
	var out []map[string]string
	for _, doc := range bytes.Split(b, []byte("<?xml ")) {
		i := bytes.Index(doc, []byte("<plist"))
		if i < 0 {
			continue
		}
		d := xml.NewDecoder(bytes.NewReader(doc[i:]))
		var cur map[string]string
		key := ""
		for {
			t, err := d.Token()
			if err != nil {
				break
			}
			switch e := t.(type) {
			case xml.StartElement:
				switch {
				case e.Name.Local == "plist" || cur == nil && e.Name.Local == "array":
				case cur == nil && e.Name.Local == "dict":
					cur = map[string]string{}
				case cur != nil && (e.Name.Local == "key" || e.Name.Local == "string" || e.Name.Local == "integer" || e.Name.Local == "real"):
					var s string
					if d.DecodeElement(&s, &e) != nil {
						break
					}
					if e.Name.Local == "key" {
						key = s
					} else {
						cur[key] = s
					}
				case cur != nil && (e.Name.Local == "true" || e.Name.Local == "false"):
					cur[key] = map[string]string{"true": "1", "false": "0"}[e.Name.Local]
				default:
					_ = d.Skip()
				}
			case xml.EndElement:
				if e.Name.Local == "dict" && cur != nil {
					out = append(out, cur)
					cur = nil
				}
			}
		}
	}
	return out
}

var partNames = map[string]string{"left": "E", "right": "D", "case": "estojo"}

// pmsetBatteries reads `pmset -g accps -xml`: one entry per accessory, or one per part (left, right, case).
func pmsetBatteries(out []byte) []model.Battery {
	var l []model.Battery
	groups := map[string]int{}
	for _, d := range plistDicts(out) {
		name := strings.TrimSpace(d["Name"])
		level, err := strconv.Atoi(d["Current Capacity"])
		if name == "" || err != nil || d["Is Present"] == "0" {
			continue
		}
		if max, _ := strconv.Atoi(d["Max Capacity"]); max > 0 && max != 100 {
			level = level * 100 / max
		}
		b := model.Battery{Name: clip(name, 60), Kind: batteryKind(d["Accessory Category"]), Level: percent(level), Charging: d["Is Charging"] == "1"}
		b.Low, _ = strconv.Atoi(d["Low Warn Level"])
		part := partNames[strings.ToLower(d["Part Identifier"])]
		if part == "" {
			l = append(l, b)
			continue
		}
		g := d["Group Identifier"]
		if g == "" {
			g = name
		}
		p := model.BatteryPart{Name: part, Level: b.Level, Charging: b.Charging}
		if i, ok := groups[g]; ok {
			l[i].Parts = append(l[i].Parts, p)
			if len(b.Name) < len(l[i].Name) {
				l[i].Name = b.Name
			}
		} else {
			groups[g] = len(l)
			b.Parts = []model.BatteryPart{p}
			l = append(l, b)
		}
	}
	for i := range l {
		sumParts(&l[i])
	}
	return l
}

// sumParts orders the parts and takes the level of the whole from the weakest side: the case is not worn.
func sumParts(b *model.Battery) {
	if len(b.Parts) == 0 {
		return
	}
	order := map[string]int{"E": 0, "D": 1, "estojo": 2}
	sort.SliceStable(b.Parts, func(i, j int) bool { return order[b.Parts[i].Name] < order[b.Parts[j].Name] })
	b.Level, b.Charging = b.Parts[0].Level, b.Parts[0].Charging
	for _, p := range b.Parts[1:] {
		if p.Name != "estojo" && p.Level < b.Level {
			b.Level, b.Charging = p.Level, p.Charging
		}
	}
}

var pmsetLine = regexp.MustCompile(`(?m)^ -(.+?) \(id=\d+\)\s+(\d+)%;[ \t]*([^\n]*)$`)

func pmsetText(out string) []model.Battery {
	var l []model.Battery
	for _, m := range pmsetLine.FindAllStringSubmatch(out, -1) {
		n, _ := strconv.Atoi(m[2])
		l = append(l, model.Battery{Name: clip(m[1], 60), Kind: "other", Level: percent(n), Charging: strings.HasPrefix(m[3], "charging")})
	}
	return l
}

// profilerBatteries reads the connected devices of `system_profiler SPBluetoothDataType -json` that have a level.
func profilerBatteries(out []byte) []model.Battery {
	var in struct {
		Data []struct {
			Connected []map[string]map[string]any `json:"device_connected"`
		} `json:"SPBluetoothDataType"`
	}
	if json.Unmarshal(out, &in) != nil {
		return nil
	}
	var l []model.Battery
	for _, d := range in.Data {
		for _, dev := range d.Connected {
			for name, v := range dev {
				level := func(k string) (int, bool) {
					s, _ := v["device_batteryLevel"+k].(string)
					n, err := strconv.Atoi(strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(s), "%")))
					return percent(n), err == nil
				}
				kind, _ := v["device_minorType"].(string)
				b := model.Battery{Name: clip(name, 60), Kind: batteryKind(kind)}
				for _, p := range []string{"Left", "Right", "Case"} {
					if n, ok := level(p); ok {
						b.Parts = append(b.Parts, model.BatteryPart{Name: partNames[strings.ToLower(p)], Level: n})
					}
				}
				n, ok := level("Main")
				b.Level = n
				if len(b.Parts) == 0 && !ok {
					continue
				}
				sumParts(&b)
				l = append(l, b)
			}
		}
	}
	return l
}

var (
	upowerKind = regexp.MustCompile(`^  ([a-z][a-z-]*)$`)
	upowerKV   = regexp.MustCompile(`^ +([a-z][a-z -]*):\s+(.*)$`)
)

func upowerBatteries(ctx context.Context) ([]model.Battery, error) {
	bin, err := exec.LookPath("upower")
	if err != nil {
		return nil, nil // no UPower: usually a server, without peripherals
	}
	out, err := outOf(ctx, 8*time.Second, bin, "-d")
	if err != nil {
		return nil, err
	}
	return parseUpower(string(out)), nil
}

// parseUpower reads `upower -d` and keeps what does not power the computer: the mouse, not the laptop's battery.
func parseUpower(out string) []model.Battery {
	var l []model.Battery
	for _, sec := range strings.Split("\n"+out, "\nDevice: ")[1:] {
		path, body, _ := strings.Cut(sec, "\n")
		kind, kv := "", map[string]string{}
		for _, line := range strings.Split(body, "\n") {
			if m := upowerKind.FindStringSubmatch(line); m != nil {
				kind = m[1]
			} else if m := upowerKV.FindStringSubmatch(line); m != nil {
				kv[m[1]] = strings.TrimSpace(m[2])
			} else if line != "" && !strings.HasPrefix(line, " ") {
				break // "Daemon:" and what follows
			}
		}
		pct, _, _ := strings.Cut(kv["percentage"], "%")
		n, err := strconv.ParseFloat(pct, 64)
		if err != nil || kv["power supply"] != "no" || kv["present"] == "no" || strings.HasSuffix(path, "/DisplayDevice") {
			continue
		}
		name := kv["model"]
		if name == "" {
			name = kind
		}
		l = append(l, model.Battery{Name: clip(name, 60), Kind: batteryKind(kind), Level: percent(int(n + .5)), Charging: kv["state"] == "charging"})
	}
	return l
}

func percent(n int) int { return min(100, max(0, n)) }

func batteryKind(s string) string {
	s = strings.ToLower(s)
	for _, k := range [][2]string{{"mouse", "mouse"}, {"keyboard", "keyboard"}, {"trackpad", "trackpad"}, {"touchpad", "trackpad"},
		{"head", "headset"}, {"earbud", "headset"}, {"game", "gamepad"}, {"gaming", "gamepad"}, {"joystick", "gamepad"},
		{"speaker", "speaker"}, {"pen", "pen"}, {"stylus", "pen"}, {"watch", "watch"}, {"phone", "phone"}} {
		if strings.Contains(s, k[0]) {
			return k[1]
		}
	}
	return "other"
}
