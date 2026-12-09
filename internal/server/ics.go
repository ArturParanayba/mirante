package server

import (
	"bufio"
	"fmt"
	"io"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/teambition/rrule-go"
)

// Event is one calendar occurrence, already expanded from its repeat rule.
type Event struct {
	ID     string   `json:"id"`
	Cal    string   `json:"cal"`
	Title  string   `json:"title"`
	Start  int64    `json:"start"`
	End    int64    `json:"end"`
	Where  string   `json:"where"`
	Link   string   `json:"link,omitempty"`
	People []string `json:"people"`
	Desc   string   `json:"desc,omitempty"`
}

type prop struct {
	name   string
	params map[string]string
	value  string
}

type vevent struct {
	props []prop
}

func (v *vevent) get(name string) *prop {
	for i := range v.props {
		if v.props[i].name == name {
			return &v.props[i]
		}
	}
	return nil
}

func (v *vevent) all(name string) []prop {
	var out []prop
	for _, p := range v.props {
		if p.name == name {
			out = append(out, p)
		}
	}
	return out
}

// parseICS reads VEVENT blocks; nested blocks (VALARM) are skipped.
func parseICS(r io.Reader) (events []*vevent, calTZ string, err error) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 64*1024), 4*1024*1024)
	var lines []string
	for sc.Scan() {
		l := strings.TrimRight(sc.Text(), "\r")
		if (strings.HasPrefix(l, " ") || strings.HasPrefix(l, "\t")) && len(lines) > 0 {
			lines[len(lines)-1] += l[1:]
			continue
		}
		lines = append(lines, l)
	}
	if err := sc.Err(); err != nil {
		return nil, "", err
	}
	var cur *vevent
	depth := 0
	for _, l := range lines {
		p, ok := parseLine(l)
		if !ok {
			continue
		}
		switch {
		case p.name == "BEGIN" && p.value == "VEVENT":
			cur, depth = &vevent{}, 0
		case p.name == "BEGIN" && cur != nil:
			depth++
		case p.name == "END" && p.value == "VEVENT" && cur != nil:
			events = append(events, cur)
			cur = nil
		case p.name == "END" && cur != nil:
			depth--
		case cur != nil && depth == 0:
			cur.props = append(cur.props, p)
		case cur == nil && p.name == "X-WR-TIMEZONE":
			calTZ = p.value
		}
	}
	return events, calTZ, nil
}

func parseLine(l string) (prop, bool) {
	inQ := false
	colon := -1
	for i, r := range l {
		if r == '"' {
			inQ = !inQ
		} else if r == ':' && !inQ {
			colon = i
			break
		}
	}
	if colon < 0 {
		return prop{}, false
	}
	head, val := l[:colon], l[colon+1:]
	parts := splitParams(head)
	p := prop{name: strings.ToUpper(parts[0]), params: map[string]string{}, value: val}
	for _, kv := range parts[1:] {
		if k, v, ok := strings.Cut(kv, "="); ok {
			p.params[strings.ToUpper(k)] = strings.Trim(v, `"`)
		}
	}
	return p, true
}

func splitParams(s string) []string {
	var out []string
	inQ, start := false, 0
	for i, r := range s {
		if r == '"' {
			inQ = !inQ
		} else if r == ';' && !inQ {
			out = append(out, s[start:i])
			start = i + 1
		}
	}
	return append(out, s[start:])
}

var textUnescape = strings.NewReplacer(`\n`, "\n", `\N`, "\n", `\,`, ",", `\;`, ";", `\\`, `\`)

func text(p *prop) string {
	if p == nil {
		return ""
	}
	return textUnescape.Replace(p.value)
}

// parseTime returns the time, whether it is a whole day, and the location it was given in.
func parseTime(p *prop, def *time.Location) (time.Time, bool, *time.Location, error) {
	if p == nil {
		return time.Time{}, false, nil, fmt.Errorf("sem data")
	}
	v := p.value
	if p.params["VALUE"] == "DATE" || len(v) == 8 {
		t, err := time.ParseInLocation("20060102", v, def)
		return t, true, def, err
	}
	if strings.HasSuffix(v, "Z") {
		t, err := time.Parse("20060102T150405Z", v)
		return t, false, def, err
	}
	loc := def
	if tz := p.params["TZID"]; tz != "" {
		if l, err := time.LoadLocation(tz); err == nil {
			loc = l
		}
	}
	t, err := time.ParseInLocation("20060102T150405", v, loc)
	return t, false, loc, err
}

var (
	meetRe  = regexp.MustCompile(`https://meet\.google\.com/[a-z]{3}-[a-z]{4}-[a-z]{3}`)
	zoomRe  = regexp.MustCompile(`https://([a-z0-9-]+\.)?zoom\.us/(j|my|w)/[A-Za-z0-9?=&._-]+`)
	teamsRe = regexp.MustCompile(`https://teams\.microsoft\.com/l/meetup-join/[^\s"<>]+`)
	tagRe   = regexp.MustCompile(`<[^>]+>`)
)

func findLink(s ...string) string {
	for _, x := range s {
		for _, re := range []*regexp.Regexp{meetRe, zoomRe, teamsRe} {
			if m := re.FindString(x); m != "" {
				return m
			}
		}
	}
	return ""
}

func cleanDesc(s string) string {
	s = strings.NewReplacer("<br>", "\n", "<br/>", "\n", "<br />", "\n", "&nbsp;", " ", "&amp;", "&").Replace(s)
	s = tagRe.ReplaceAllString(s, "")
	// Google's own "join with Google Meet" block is noise on the iPad: the link is shown on its own
	if i := strings.Index(s, "-::~:~::~:~"); i >= 0 {
		s = s[:i]
	}
	s = strings.TrimSpace(s)
	if r := []rune(s); len(r) > 1500 {
		s = string(r[:1500]) + "…"
	}
	return s
}

// expand turns the calendar's events into occurrences that end after from and start before to.
func expand(evs []*vevent, calTZ, cal string, from, to time.Time) []Event {
	def := time.Local
	if calTZ != "" {
		if l, err := time.LoadLocation(calTZ); err == nil {
			def = l
		}
	}
	type key struct {
		uid string
		at  int64
	}
	overrides := map[key]*vevent{}
	for _, e := range evs {
		if rid := e.get("RECURRENCE-ID"); rid != nil {
			if t, _, _, err := parseTime(rid, def); err == nil {
				overrides[key{text(e.get("UID")), t.Unix()}] = e
			}
		}
	}
	var out []Event
	add := func(e *vevent, s, en time.Time, allDay bool) {
		if allDay || strings.EqualFold(text(e.get("STATUS")), "CANCELLED") || !en.After(from) || !s.Before(to) {
			return
		}
		where, desc := text(e.get("LOCATION")), text(e.get("DESCRIPTION"))
		conf := ""
		if c := e.get("X-GOOGLE-CONFERENCE"); c != nil {
			conf = c.value
		}
		var people []string
		for _, a := range e.all("ATTENDEE") {
			n := a.params["CN"]
			if n == "" || strings.Contains(n, "@") {
				n = strings.TrimPrefix(strings.ToLower(a.value), "mailto:")
				n, _, _ = strings.Cut(n, "@")
			}
			if n != "" && len(people) < 40 {
				people = append(people, n)
			}
		}
		out = append(out, Event{ID: fmt.Sprintf("%s|%d", text(e.get("UID")), s.Unix()), Cal: cal, Title: text(e.get("SUMMARY")),
			Start: s.UnixMilli(), End: en.UnixMilli(), Where: where, Link: findLink(conf, where, desc), People: people, Desc: cleanDesc(desc)})
	}
	for _, e := range evs {
		if e.get("RECURRENCE-ID") != nil {
			continue
		}
		start, allDay, loc, err := parseTime(e.get("DTSTART"), def)
		if err != nil {
			continue
		}
		dur := time.Hour
		if end, _, _, err := parseTime(e.get("DTEND"), def); err == nil {
			dur = end.Sub(start)
		} else if d := e.get("DURATION"); d != nil {
			if x, err := parseDuration(d.value); err == nil {
				dur = x
			}
		} else if allDay {
			dur = 24 * time.Hour
		}
		rr := e.get("RRULE")
		if rr == nil {
			add(e, start, start.Add(dur), allDay)
			continue
		}
		opt, err := rrule.StrToROptionInLocation(rr.value, loc)
		if err != nil {
			continue
		}
		opt.Dtstart = start
		r, err := rrule.NewRRule(*opt)
		if err != nil {
			continue
		}
		set := rrule.Set{}
		set.RRule(r)
		for _, ex := range e.all("EXDATE") {
			for _, v := range strings.Split(ex.value, ",") {
				exp := ex
				exp.value = v
				if t, _, _, err := parseTime(&exp, loc); err == nil {
					set.ExDate(t)
				}
			}
		}
		uid := text(e.get("UID"))
		for _, at := range set.Between(from.Add(-dur), to, true) {
			if o := overrides[key{uid, at.Unix()}]; o != nil {
				os, oAll, _, err := parseTime(o.get("DTSTART"), def)
				if err != nil {
					continue
				}
				oe, _, _, err := parseTime(o.get("DTEND"), def)
				if err != nil {
					oe = os.Add(dur)
				}
				add(o, os, oe, oAll)
				continue
			}
			add(e, at, at.Add(dur), allDay)
		}
	}
	// an override can move an occurrence into the window from outside it
	for _, o := range overrides {
		os, oAll, _, err := parseTime(o.get("DTSTART"), def)
		if err != nil {
			continue
		}
		oe, _, _, err := parseTime(o.get("DTEND"), def)
		if err != nil {
			continue
		}
		id := fmt.Sprintf("%s|%d", text(o.get("UID")), os.Unix())
		dup := false
		for _, x := range out {
			if x.ID == id {
				dup = true
				break
			}
		}
		if !dup {
			add(o, os, oe, oAll)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Start < out[j].Start })
	return out
}

var durRe = regexp.MustCompile(`^P(?:(\d+)W)?(?:(\d+)D)?(?:T(?:(\d+)H)?(?:(\d+)M)?(?:(\d+)S)?)?$`)

func parseDuration(s string) (time.Duration, error) {
	m := durRe.FindStringSubmatch(s)
	if m == nil {
		return 0, fmt.Errorf("duração inválida")
	}
	n := func(i int) time.Duration {
		var v int
		fmt.Sscan(m[i], &v)
		return time.Duration(v)
	}
	return n(1)*7*24*time.Hour + n(2)*24*time.Hour + n(3)*time.Hour + n(4)*time.Minute + n(5)*time.Second, nil
}
