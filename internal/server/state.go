package server

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

// Stored is what the server keeps between restarts: paired devices, buttons added on the iPad, limit history.
type Stored struct {
	Devices   []Device             `json:"devices"`
	Custom    []Custom             `json:"custom"`
	LimitHist map[string][]LimitPt `json:"limitHist"`
	Values    map[string]Value     `json:"values"`
	Notes     map[string]Note      `json:"notes"`
	Favs      []string             `json:"favs,omitempty"` // deck buttons also shown in Favoritos ("computador:botão")
}

type Device struct {
	Name        string `json:"name"`
	TokenSHA256 string `json:"tokenSha256,omitempty"`
	ID          string `json:"id,omitempty"` // only in Devices(): the start of the token hash
	CreatedAt   int64  `json:"createdAt"`
	SeenAt      int64  `json:"seenAt"`
}

// Custom is a button made on the iPad: it can only open an app, open an address or press a shortcut.
type Custom struct {
	ID      string `json:"id"`
	Machine string `json:"machine"`
	Tab     string `json:"tab"`
	Label   string `json:"label"`
	Icon    string `json:"icon"`
	Kind    string `json:"kind"`
	Value   string `json:"value"`
}

type LimitPt struct {
	At   int64   `json:"t"`
	Used float64 `json:"u"`
}

func statePath() string { return filepath.Join(StateDir(), "state.json") }

func loadStored() *Stored {
	s := &Stored{LimitHist: map[string][]LimitPt{}}
	if b, err := os.ReadFile(statePath()); err == nil {
		_ = json.Unmarshal(b, s)
	}
	if s.LimitHist == nil {
		s.LimitHist = map[string][]LimitPt{}
	}
	if s.Values == nil {
		s.Values = map[string]Value{}
	}
	if s.Notes == nil {
		s.Notes = map[string]Note{}
	}
	return s
}

func (s *Stored) save() error { return writePrivate(statePath(), s) }

// pairing: `mirante pair` writes a one-time code here; the running server reads it when a device pairs.
type pairFile struct {
	CodeSHA256 string `json:"codeSha256"`
	Expires    int64  `json:"expires"`
	Internet   bool   `json:"internet,omitempty"` // the code also works from the internet (Tailscale Funnel)
}

func pairPath() string { return filepath.Join(StateDir(), "pair.json") }

func NewPairCode() (string, error) { return NewPairCodeFor(false) }

// NewPairCodeFor makes a pairing code; only one made for the internet pairs a tablet that comes through Funnel.
func NewPairCodeFor(internet bool) (string, error) {
	raw := randToken(5)[:8]
	code := raw[:4] + "-" + raw[4:]
	if err := writePrivate(pairPath(), pairFile{CodeSHA256: hashToken(raw), Expires: time.Now().Add(10 * time.Minute).UnixMilli(), Internet: internet}); err != nil {
		return "", err
	}
	return code, nil
}
