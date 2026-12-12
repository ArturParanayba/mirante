package server

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/ArturParanayba/mirante/internal/model"
)

// The tablet's layout lives in the state folder: the tablet and the setup page both change it.
func layoutPath() string { return filepath.Join(StateDir(), "layout.json") }

// LoadLayout reads the saved layout, or the default one when there is none (or it no longer validates).
func LoadLayout() model.Layout {
	b, err := os.ReadFile(layoutPath())
	if err == nil {
		var l model.Layout
		if json.Unmarshal(b, &l) == nil && l.Normalize() == nil {
			return l
		}
	}
	return model.DefaultLayout()
}

// SaveLayout validates and writes a layout; the running server picks it up within a couple of seconds.
func SaveLayout(l *model.Layout) error {
	if err := l.Normalize(); err != nil {
		return err
	}
	return writePrivate(layoutPath(), l)
}

// LayoutInfo is what an editor needs: the layout, the widget catalog and the ready-made layouts.
type LayoutInfo struct {
	Layout    model.Layout       `json:"layout"`
	Catalog   []model.WidgetType `json:"catalog"`
	Kinds     map[string]string  `json:"kinds"`
	Templates []model.Template   `json:"templates"`
}

func NewLayoutInfo(l model.Layout) LayoutInfo {
	return LayoutInfo{Layout: l, Catalog: model.WidgetTypes, Kinds: model.PageKinds, Templates: model.Templates()}
}

func layoutMod() time.Time {
	if st, err := os.Stat(layoutPath()); err == nil {
		return st.ModTime()
	}
	return time.Time{}
}

// watchLayout reloads the layout when the file changes (the setup page writes it from another process).
func (h *Hub) watchLayout(ctx context.Context) {
	t := time.NewTicker(2 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
		h.applyRevokes()
		m := layoutMod()
		h.mu.Lock()
		same := m.Equal(h.layoutAt)
		h.mu.Unlock()
		if same {
			continue
		}
		l := LoadLayout()
		h.mu.Lock()
		h.layout, h.layoutAt = l, m
		h.mu.Unlock()
		h.changed()
	}
}

func (s *srv) getLayout(w http.ResponseWriter, r *http.Request) {
	s.h.mu.Lock()
	l := model.CloneLayout(s.h.layout)
	s.h.mu.Unlock()
	writeJSON(w, 200, NewLayoutInfo(l))
}

func (s *srv) putLayout(w http.ResponseWriter, r *http.Request) {
	var l model.Layout
	if !readJSON(w, r, 64<<10, &l) {
		return
	}
	if err := SaveLayout(&l); err != nil {
		fail(w, 400, err.Error())
		return
	}
	s.h.mu.Lock()
	s.h.layout, s.h.layoutAt = l, layoutMod()
	s.h.mu.Unlock()
	s.h.changed()
	writeJSON(w, 200, l)
}
