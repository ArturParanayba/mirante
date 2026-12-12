package server

import (
	"fmt"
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

// Note is the list of a "Notas" widget, kept by widget id.
type Note struct {
	Items []NoteItem `json:"items"`
	At    int64      `json:"at"`
}

type NoteItem struct {
	T    string `json:"t"`
	Done bool   `json:"done,omitempty"`
}

const maxNotes = 30

var noteID = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,23}$`)

func (s *srv) putNote(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var in Note
	if !noteID.MatchString(id) || !readJSON(w, r, 32<<10, &in) {
		if !noteID.MatchString(id) {
			fail(w, 400, "nota inválida")
		}
		return
	}
	if len(in.Items) > 60 {
		fail(w, 400, "no máximo 60 itens por lista")
		return
	}
	items := []NoteItem{}
	for _, it := range in.Items {
		it.T = strings.TrimSpace(it.T)
		if it.T == "" {
			continue
		}
		if len([]rune(it.T)) > 200 {
			fail(w, 400, "item com mais de 200 letras")
			return
		}
		items = append(items, it)
	}
	s.h.mu.Lock()
	s.h.stored.Notes[id] = Note{Items: items, At: time.Now().UnixMilli()}
	if len(s.h.stored.Notes) > maxNotes {
		old := ""
		for k, n := range s.h.stored.Notes {
			if old == "" || n.At < s.h.stored.Notes[old].At {
				old = k
			}
		}
		delete(s.h.stored.Notes, old)
	}
	s.h.mu.Unlock()
	s.h.saveStored()
	s.h.changed()
	writeJSON(w, 200, map[string]bool{"ok": true})
}

var musicActions = map[string]bool{"playpause": true, "next": true, "prev": true}

// musicAction sends play/pause, next or previous to the Mac whose player the tablet is showing.
func (s *srv) musicAction(w http.ResponseWriter, r *http.Request) {
	a := r.PathValue("action")
	if !musicActions[a] {
		fail(w, 400, "ação inválida")
		return
	}
	m := s.h.snapshot().Music
	if m == nil || !s.h.enqueue(m.Machine, model.Command{Type: "media", Action: a}) {
		fail(w, 503, "nenhum player aberto")
		return
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}

const maxFavs = 60

var favID = regexp.MustCompile(`^[A-Za-z0-9._-]{1,64}:[A-Za-z0-9._-]{1,64}$`)

// putFav puts a deck button in Favoritos or takes it out. Only the button's id is kept: a favorite is the same
// button, so it runs exactly what its computer has for it and the tablet still never creates a command.
func (s *srv) putFav(w http.ResponseWriter, r *http.Request) {
	var in struct {
		ID string `json:"id"`
		On bool   `json:"on"`
	}
	if !readJSON(w, r, 1024, &in) {
		return
	}
	if !favID.MatchString(in.ID) {
		fail(w, 400, "botão inválido")
		return
	}
	s.h.mu.Lock()
	favs := setFav(s.h.stored.Favs, in.ID, in.On)
	full := len(favs) > maxFavs
	if !full {
		s.h.stored.Favs = favs
	}
	s.h.mu.Unlock()
	if full {
		fail(w, 400, fmt.Sprintf("no máximo %d favoritos", maxFavs))
		return
	}
	s.h.saveStored()
	s.h.changed()
	writeJSON(w, 200, map[string]bool{"ok": true})
}

// setFav adds id to the end of the list or removes it, without repeating it.
func setFav(favs []string, id string, on bool) []string {
	out := make([]string, 0, len(favs)+1)
	for _, f := range favs {
		if f != id {
			out = append(out, f)
		}
	}
	if on {
		out = append(out, id)
	}
	return out
}
