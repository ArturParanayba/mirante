package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"
)

var httpc = &http.Client{Timeout: 20 * time.Second}

func get(ctx context.Context, u string, hdr map[string]string, limit int64) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, errors.New("endereço inválido")
	}
	req.Header.Set("User-Agent", "Mirante")
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	res, err := httpc.Do(req)
	if err != nil {
		return nil, errors.New("sem conexão")
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return nil, fmt.Errorf("HTTP %d", res.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(res.Body, limit+1))
	if err != nil {
		return nil, errors.New("leitura interrompida")
	}
	if int64(len(b)) > limit {
		return nil, errors.New("resposta grande demais")
	}
	return b, nil
}

// calendars reads every calendar every 5 minutes. Errors never include the address, which is a secret.
func (h *Hub) calendars(ctx context.Context) {
	for {
		now := time.Now()
		from, to := now.Add(-24*time.Hour), now.Add(15*24*time.Hour)
		var all []Event
		errs := map[string]string{}
		for _, c := range h.cfg.Calendars {
			b, err := get(ctx, c.URL, nil, 20<<20)
			if err != nil {
				errs[c.Name] = err.Error()
				log.Printf("agenda %s: %v", c.Name, err)
				h.mu.Lock()
				for _, e := range h.events { // keep the last reading of this calendar
					if e.Cal == c.Name {
						all = append(all, e)
					}
				}
				h.mu.Unlock()
				continue
			}
			evs, tz, err := parseICS(strings.NewReader(string(b)))
			if err != nil {
				errs[c.Name] = "arquivo iCal inválido"
				continue
			}
			all = append(all, expand(evs, tz, c.Name, from, to)...)
		}
		sort.SliceStable(all, func(i, j int) bool { return all[i].Start < all[j].Start })
		h.mu.Lock()
		h.events, h.calErr = all, errs
		h.mu.Unlock()
		h.changed()
		select {
		case <-ctx.Done():
			return
		case <-time.After(5 * time.Minute):
		}
	}
}

// ---------- Trello ----------

type Board struct {
	Name    string      `json:"name"`
	URL     string      `json:"url"`
	Lists   []string    `json:"lists"`
	Columns []string    `json:"columns"`
	Extra   []string    `json:"extra"`
	MoveTo  []string    `json:"moveTo"`
	Filters [][2]string `json:"filters"`
	Done    string      `json:"done"`
	Cards   []Card      `json:"cards"`
	listIDs map[string]string
}

type Card struct {
	ID     string      `json:"id"`
	List   string      `json:"list"`
	Name   string      `json:"name"`
	Due    int64       `json:"due"`
	Labels [][2]string `json:"labels"`
	Desc   string      `json:"desc"`
	URL    string      `json:"url"`
}

func (t *TrelloCfg) auth() map[string]string {
	return map[string]string{"Authorization": fmt.Sprintf(`OAuth oauth_consumer_key="%s", oauth_token="%s"`, t.Key, t.Token)}
}

func (h *Hub) trelloLoop(ctx context.Context) {
	t := h.cfg.Trello
	if t == nil || t.Key == "" || t.Token == "" || t.Board == "" {
		return
	}
	for {
		b, err := fetchBoard(ctx, t)
		h.mu.Lock()
		if err != nil {
			h.boardErr = err.Error()
			log.Printf("trello: %v", err)
		} else {
			h.board, h.boardErr = b, ""
		}
		h.mu.Unlock()
		h.changed()
		select {
		case <-ctx.Done():
			return
		case <-time.After(2 * time.Minute):
		case <-h.trelloNow:
		}
	}
}

func fetchBoard(ctx context.Context, t *TrelloCfg) (*Board, error) {
	q := url.Values{
		"fields": {"name,url"}, "lists": {"open"}, "list_fields": {"name,pos"}, "cards": {"open"},
		"card_fields": {"name,due,idList,labels,desc,shortUrl,pos"},
	}
	raw, err := get(ctx, "https://api.trello.com/1/boards/"+url.PathEscape(t.Board)+"?"+q.Encode(), t.auth(), 20<<20)
	if err != nil {
		return nil, err
	}
	var r struct {
		Name  string `json:"name"`
		URL   string `json:"url"`
		Lists []struct {
			ID, Name string
			Pos      float64
		} `json:"lists"`
		Cards []struct {
			ID, Name, IDList, Desc, ShortURL string
			Due                              *time.Time
			Pos                              float64
			Labels                           []struct{ Name, Color string }
		} `json:"cards"`
	}
	if err := json.Unmarshal(raw, &r); err != nil {
		return nil, errors.New("resposta do Trello inválida")
	}
	hide := map[string]bool{}
	for _, x := range t.Hide {
		hide[x] = true
	}
	b := &Board{Name: r.Name, URL: r.URL, listIDs: map[string]string{}, Done: t.Done}
	if t.Title != "" {
		b.Name = t.Title
	}
	if b.Done == "" {
		b.Done = "Feito"
	}
	sort.Slice(r.Lists, func(i, j int) bool { return r.Lists[i].Pos < r.Lists[j].Pos })
	names := map[string]string{}
	for _, l := range r.Lists {
		if hide[l.Name] {
			continue
		}
		b.Lists = append(b.Lists, l.Name)
		b.listIDs[l.Name] = l.ID
		names[l.ID] = l.Name
	}
	sort.SliceStable(r.Cards, func(i, j int) bool { return r.Cards[i].Pos < r.Cards[j].Pos })
	count := map[string]int{}
	colors := map[string]string{}
	for _, c := range r.Cards {
		ln, ok := names[c.IDList]
		if !ok {
			continue
		}
		card := Card{ID: c.ID, List: ln, Name: c.Name, Desc: c.Desc, URL: c.ShortURL, Labels: [][2]string{}}
		if c.Due != nil {
			card.Due = c.Due.UnixMilli()
		}
		for _, l := range c.Labels {
			if l.Name == "" {
				continue
			}
			card.Labels = append(card.Labels, [2]string{l.Name, l.Color})
			count[l.Name]++
			colors[l.Name] = l.Color
		}
		b.Cards = append(b.Cards, card)
	}
	b.Columns = t.Columns
	if len(b.Columns) == 0 {
		for _, l := range b.Lists {
			if len(b.Columns) < 3 && l != b.Done {
				b.Columns = append(b.Columns, l)
			}
		}
	}
	b.Extra = t.Extra
	if len(b.Extra) == 0 {
		in := map[string]bool{}
		for _, c := range b.Columns {
			in[c] = true
		}
		for _, l := range b.Lists {
			if !in[l] {
				b.Extra = append(b.Extra, l)
			}
		}
	}
	b.MoveTo = t.MoveTo
	if len(b.MoveTo) == 0 {
		b.MoveTo = b.Lists
	}
	filters := t.Filters
	if len(filters) == 0 {
		for n := range count {
			filters = append(filters, n)
		}
		sort.Slice(filters, func(i, j int) bool { return count[filters[i]] > count[filters[j]] })
		if len(filters) > 10 {
			filters = filters[:10]
		}
	}
	for _, f := range filters {
		b.Filters = append(b.Filters, [2]string{f, colors[f]})
	}
	if b.Cards == nil {
		b.Cards = []Card{}
	}
	return b, nil
}

// moveCard moves a card of the board to one of its lists. Both must belong to the board shown.
func (h *Hub) moveCard(ctx context.Context, cardID, list string) error {
	t := h.cfg.Trello
	h.mu.Lock()
	b := h.board
	var listID string
	known := false
	if b != nil {
		listID = b.listIDs[list]
		for _, c := range b.Cards {
			known = known || c.ID == cardID
		}
	}
	allowed := false
	if b != nil {
		for _, l := range b.MoveTo {
			allowed = allowed || l == list
		}
	}
	h.mu.Unlock()
	if t == nil || !known || listID == "" || !allowed {
		return errors.New("cartão ou lista desconhecidos")
	}
	req, _ := http.NewRequestWithContext(ctx, http.MethodPut,
		"https://api.trello.com/1/cards/"+url.PathEscape(cardID)+"?"+url.Values{"idList": {listID}, "pos": {"top"}}.Encode(), nil)
	for k, v := range t.auth() {
		req.Header.Set(k, v)
	}
	res, err := httpc.Do(req)
	if err != nil {
		return errors.New("sem conexão com o Trello")
	}
	res.Body.Close()
	if res.StatusCode != 200 {
		return fmt.Errorf("o Trello recusou (HTTP %d)", res.StatusCode)
	}
	h.mu.Lock()
	for i := range h.board.Cards {
		if h.board.Cards[i].ID == cardID {
			h.board.Cards[i].List = list
		}
	}
	h.mu.Unlock()
	h.changed()
	select {
	case h.trelloNow <- struct{}{}:
	default:
	}
	return nil
}

func (h *Hub) cardURL(id string) string {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.board == nil {
		return ""
	}
	for _, c := range h.board.Cards {
		if c.ID == id {
			return c.URL
		}
	}
	return ""
}
