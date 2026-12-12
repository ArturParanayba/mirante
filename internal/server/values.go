package server

import (
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/ArturParanayba/mirante/internal/model"
)

// Value is a number or a short text pushed by `mirante push` (or curl with a computer's token), shown by the
// "Valor" widget. Numbers keep their last 60 points for the small chart.
type Value struct {
	Text string    `json:"text"`
	Num  *float64  `json:"num,omitempty"`
	At   int64     `json:"at"`
	Hist []float64 `json:"hist,omitempty"`
	From string    `json:"from"`
}

const maxValues = 100

var valueKey = regexp.MustCompile(`^[a-z0-9][a-z0-9_.-]{0,39}$`)

func (s *srv) pushValue(w http.ResponseWriter, r *http.Request) {
	var in struct{ Key, Value string }
	if !readJSON(w, r, 4096, &in) {
		return
	}
	in.Key = strings.ToLower(strings.TrimSpace(in.Key))
	in.Value = strings.TrimSpace(in.Value)
	if !valueKey.MatchString(in.Key) {
		fail(w, 400, "nome inválido: letras minúsculas, números, ponto, hífen ou sublinhado, até 40")
		return
	}
	if len([]rune(in.Value)) > 200 {
		fail(w, 400, "valor com mais de 200 letras")
		return
	}
	v := Value{Text: in.Value, At: time.Now().UnixMilli(), From: agentID(r)}
	s.h.mu.Lock()
	old, had := s.h.stored.Values[in.Key]
	if n, err := strconv.ParseFloat(strings.Replace(in.Value, ",", ".", 1), 64); err == nil {
		v.Num = &n
		if had && old.Num != nil {
			v.Hist = old.Hist
		}
		v.Hist = append(v.Hist, n)
		if len(v.Hist) > 60 {
			v.Hist = v.Hist[len(v.Hist)-60:]
		}
	}
	if in.Value == "" { // an empty value removes the key
		delete(s.h.stored.Values, in.Key)
	} else {
		s.h.stored.Values[in.Key] = v
	}
	if len(s.h.stored.Values) > maxValues { // too many: forget the oldest
		keys := make([]string, 0, len(s.h.stored.Values))
		for k := range s.h.stored.Values {
			keys = append(keys, k)
		}
		sort.Slice(keys, func(i, j int) bool { return s.h.stored.Values[keys[i]].At < s.h.stored.Values[keys[j]].At })
		for _, k := range keys[:len(keys)-maxValues] {
			delete(s.h.stored.Values, k)
		}
	}
	s.h.mu.Unlock()
	s.h.saveStored()
	s.h.changed()
	writeJSON(w, 200, map[string]bool{"ok": true})
}

// openGitHub opens on the computer a GitHub page the tablet is showing: only addresses the computers reported.
func (s *srv) openGitHub(w http.ResponseWriter, r *http.Request) {
	var in struct{ URL string }
	if !readJSON(w, r, 4096, &in) {
		return
	}
	known := false
	if g := s.h.snapshot().GitHub; g != nil {
		for _, list := range [][]model.GHItem{g.Reviews, g.Mine, g.Issues, g.Notifs} {
			for _, it := range list {
				known = known || it.URL == in.URL
			}
		}
	}
	if !known || !strings.HasPrefix(in.URL, "https://github.com/") || !model.ValidURL(in.URL) {
		fail(w, 404, "esse endereço não está na lista do GitHub")
		return
	}
	if id := s.linksMachine(); id == "" || !s.h.enqueue(id, model.Command{Type: "open", Value: in.URL}) {
		fail(w, 503, "nenhum computador disponível")
		return
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}
