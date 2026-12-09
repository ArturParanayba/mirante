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
	"strings"
	"time"

	"github.com/ArturParanayba/mirante/internal/model"
)

// WeatherCfg is the place whose weather the clock shows (Open-Meteo, no key needed).
type WeatherCfg struct {
	Place string  `json:"place"`
	Lat   float64 `json:"lat"`
	Lon   float64 `json:"lon"`
}

// CheckCfg is a site the server opens every minute: green while it answers (and shows Expect, when set).
type CheckCfg struct {
	Name   string `json:"name"`
	URL    string `json:"url"`
	Expect string `json:"expect,omitempty"`
}

// ---------- weather ----------

type Weather struct {
	Place    string    `json:"place"`
	Temp     float64   `json:"temp"`
	Feels    float64   `json:"feels"`
	Code     int       `json:"code"`
	Day      bool      `json:"day"`
	Max      float64   `json:"max"`
	Min      float64   `json:"min"`
	Rain     int       `json:"rain"` // chance of rain today, %
	Tomorrow *DayCast  `json:"tomorrow,omitempty"`
	Hours    []HourPre `json:"hours,omitempty"` // the next 12 hours
	At       int64     `json:"at"`
}

type DayCast struct {
	Code int     `json:"code"`
	Max  float64 `json:"max"`
	Min  float64 `json:"min"`
	Rain int     `json:"rain"`
}

type HourPre struct {
	At   int64   `json:"at"`
	Temp float64 `json:"temp"`
	Rain int     `json:"rain"`
	Code int     `json:"code"`
}

func fetchWeather(ctx context.Context, w *WeatherCfg) (*Weather, error) {
	q := url.Values{
		"latitude": {fmt.Sprint(w.Lat)}, "longitude": {fmt.Sprint(w.Lon)}, "timezone": {"auto"}, "forecast_days": {"2"},
		"timeformat": {"unixtime"},
		"current":    {"temperature_2m,apparent_temperature,weather_code,is_day"},
		"daily":      {"weather_code,temperature_2m_max,temperature_2m_min,precipitation_probability_max"},
		"hourly":     {"temperature_2m,precipitation_probability,weather_code"},
	}
	b, err := get(ctx, "https://api.open-meteo.com/v1/forecast?"+q.Encode(), nil, 1<<20)
	if err != nil {
		return nil, err
	}
	var r struct {
		Current struct {
			Temp  float64 `json:"temperature_2m"`
			Feels float64 `json:"apparent_temperature"`
			Code  int     `json:"weather_code"`
			Day   int     `json:"is_day"`
		} `json:"current"`
		Daily struct {
			Code []int     `json:"weather_code"`
			Max  []float64 `json:"temperature_2m_max"`
			Min  []float64 `json:"temperature_2m_min"`
			Rain []*int    `json:"precipitation_probability_max"`
		} `json:"daily"`
		Hourly struct {
			Time []int64   `json:"time"`
			Temp []float64 `json:"temperature_2m"`
			Rain []*int    `json:"precipitation_probability"`
			Code []int     `json:"weather_code"`
		} `json:"hourly"`
	}
	if err := json.Unmarshal(b, &r); err != nil || len(r.Daily.Max) < 2 || len(r.Daily.Min) < 2 || len(r.Daily.Code) < 2 {
		return nil, errors.New("resposta inesperada")
	}
	pct := func(a []*int, i int) int {
		if i < len(a) && a[i] != nil {
			return *a[i]
		}
		return 0
	}
	out := &Weather{Place: w.Place, Temp: r.Current.Temp, Feels: r.Current.Feels, Code: r.Current.Code, Day: r.Current.Day == 1,
		Max: r.Daily.Max[0], Min: r.Daily.Min[0], Rain: pct(r.Daily.Rain, 0), At: time.Now().UnixMilli(),
		Tomorrow: &DayCast{Code: r.Daily.Code[1], Max: r.Daily.Max[1], Min: r.Daily.Min[1], Rain: pct(r.Daily.Rain, 1)}}
	now := time.Now().Add(-time.Hour).Unix()
	for i, t := range r.Hourly.Time {
		if t < now || i >= len(r.Hourly.Temp) || i >= len(r.Hourly.Code) {
			continue
		}
		out.Hours = append(out.Hours, HourPre{At: t * 1000, Temp: r.Hourly.Temp[i], Rain: pct(r.Hourly.Rain, i), Code: r.Hourly.Code[i]})
		if len(out.Hours) == 13 {
			break
		}
	}
	return out, nil
}

// weatherLoop reads the forecast every 15 minutes; on an error the last reading stays.
func (h *Hub) weatherLoop(ctx context.Context) {
	if h.cfg.Weather == nil {
		return
	}
	for {
		w, err := fetchWeather(ctx, h.cfg.Weather)
		if err != nil {
			log.Printf("clima: %v", err)
		} else {
			h.mu.Lock()
			h.weather = w
			h.mu.Unlock()
			h.changed()
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(15 * time.Minute):
		}
	}
}

// ---------- site checks ----------

type checkState struct {
	svc   model.Service
	fails int
}

var checkc = &http.Client{Timeout: 10 * time.Second}

func runCheck(ctx context.Context, c CheckCfg) (bool, string) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.URL, nil)
	if err != nil {
		return false, "endereço inválido"
	}
	req.Header.Set("User-Agent", "Mirante")
	t := time.Now()
	res, err := checkc.Do(req)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) || strings.Contains(err.Error(), "Timeout") {
			return false, "não respondeu em 10 s"
		}
		return false, "sem conexão"
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(res.Body, 256<<10))
	ms := time.Since(t).Milliseconds()
	if res.StatusCode >= 400 {
		return false, fmt.Sprintf("HTTP %d", res.StatusCode)
	}
	if c.Expect != "" && !strings.Contains(string(body), c.Expect) {
		return false, fmt.Sprintf("respondeu sem %q", c.Expect)
	}
	return true, fmt.Sprintf("HTTP %d · %d ms", res.StatusCode, ms)
}

// checksLoop opens every site once a minute. One failure turns it yellow, two in a row red.
func (h *Hub) checksLoop(ctx context.Context) {
	if len(h.cfg.Checks) == 0 {
		return
	}
	for {
		for _, c := range h.cfg.Checks {
			ok, detail := runCheck(ctx, c)
			now := time.Now().UnixMilli()
			h.mu.Lock()
			st := h.checks[c.Name]
			if st == nil {
				st = &checkState{svc: model.Service{ID: "http:" + c.Name, Kind: "http", Name: c.Name, URL: c.URL, Since: now}}
				h.checks[c.Name] = st
			}
			state := "ok"
			if ok {
				st.fails = 0
			} else {
				st.fails++
				state = "warn"
				if st.fails >= 2 {
					state = "fail"
				}
			}
			if state != st.svc.State {
				st.svc.Since = now
			}
			st.svc.State, st.svc.Detail, st.svc.At = state, detail, now
			h.mu.Unlock()
		}
		h.changed()
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Minute):
		}
	}
}

// ---------- command line ----------

// SetWeather looks the city up in Open-Meteo's geocoding and saves the place.
func SetWeather(city string) error {
	c, err := LoadConfig()
	if err != nil {
		return err
	}
	q := url.Values{"name": {city}, "count": {"1"}, "language": {"pt"}, "format": {"json"}}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	b, err := get(ctx, "https://geocoding-api.open-meteo.com/v1/search?"+q.Encode(), nil, 1<<20)
	if err != nil {
		return fmt.Errorf("busca da cidade: %w", err)
	}
	var r struct {
		Results []struct {
			Name      string  `json:"name"`
			Admin1    string  `json:"admin1"`
			Country   string  `json:"country"`
			Latitude  float64 `json:"latitude"`
			Longitude float64 `json:"longitude"`
		} `json:"results"`
	}
	if json.Unmarshal(b, &r) != nil || len(r.Results) == 0 {
		return fmt.Errorf("não achei %q: tente o nome da cidade sem o estado", city)
	}
	g := r.Results[0]
	c.Weather = &WeatherCfg{Place: g.Name, Lat: g.Latitude, Lon: g.Longitude}
	if err := SaveConfig(c); err != nil {
		return err
	}
	fmt.Printf("Clima de %s (%s, %s) salvo. Reinicie o servidor: systemctl --user restart mirante-server\n", g.Name, g.Admin1, g.Country)
	return nil
}

func AddCheck(name, raw, expect string) error {
	c, err := LoadConfig()
	if err != nil {
		return err
	}
	u, err := url.Parse(raw)
	if name == "" || len(name) > 30 || err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" || u.User != nil {
		return errors.New("use: mirante server check add NOME https://endereço [texto esperado]")
	}
	found := false
	for i := range c.Checks {
		if c.Checks[i].Name == name {
			c.Checks[i], found = CheckCfg{Name: name, URL: raw, Expect: expect}, true
		}
	}
	if !found {
		c.Checks = append(c.Checks, CheckCfg{Name: name, URL: raw, Expect: expect})
	}
	if err := SaveConfig(c); err != nil {
		return err
	}
	fmt.Printf("Serviço %q salvo (%d no total). Reinicie o servidor: systemctl --user restart mirante-server\n", name, len(c.Checks))
	return nil
}

func RemoveCheck(name string) error {
	c, err := LoadConfig()
	if err != nil {
		return err
	}
	out := c.Checks[:0]
	for _, k := range c.Checks {
		if k.Name != name {
			out = append(out, k)
		}
	}
	if len(out) == len(c.Checks) {
		return fmt.Errorf("não há serviço chamado %q", name)
	}
	c.Checks = out
	if err := SaveConfig(c); err != nil {
		return err
	}
	fmt.Printf("Serviço %q removido. Reinicie o servidor: systemctl --user restart mirante-server\n", name)
	return nil
}

func ListChecks() error {
	c, err := LoadConfig()
	if err != nil {
		return err
	}
	if len(c.Checks) == 0 {
		fmt.Println("Nenhum serviço configurado.")
	}
	for _, k := range c.Checks {
		e := ""
		if k.Expect != "" {
			e = fmt.Sprintf("  (espera %q)", k.Expect)
		}
		fmt.Printf("%s  %s%s\n", k.Name, k.URL, e)
	}
	return nil
}
