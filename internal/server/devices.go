package server

import (
	"crypto/subtle"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
)

// A paired tablet is removed by the setup page, which runs as another process: it writes the device's id to
// revoke.json, and the server drops the device within two seconds (or when it starts).

func revokePath() string { return filepath.Join(StateDir(), "revoke.json") }

// deviceID is the public name of a device: the start of the hash of its token (never the token).
func deviceID(tokenSHA string) string {
	if len(tokenSHA) < 16 {
		return tokenSHA
	}
	return tokenSHA[:16]
}

var devIDRe = regexp.MustCompile(`^[0-9a-f]{16}$`)

// RemoveDevice asks the server to forget a paired tablet.
func RemoveDevice(id string) error {
	if !devIDRe.MatchString(id) {
		return errors.New("aparelho inválido")
	}
	found := false
	for _, d := range loadStored().Devices {
		found = found || deviceID(d.TokenSHA256) == id
	}
	if !found {
		return errors.New("esse tablet não está pareado")
	}
	var ids []string
	if b, err := os.ReadFile(revokePath()); err == nil {
		_ = json.Unmarshal(b, &ids)
	}
	ids = append(ids, id)
	if err := writePrivate(revokePath(), ids); err != nil {
		return err
	}
	// with the server stopped, drop it from the saved state right away
	if s := loadStored(); dropDevices(s, ids) {
		return s.save()
	}
	return nil
}

func dropDevices(s *Stored, ids []string) bool {
	kept := s.Devices[:0]
	changed := false
	for _, d := range s.Devices {
		drop := false
		for _, id := range ids {
			drop = drop || deviceID(d.TokenSHA256) == id
		}
		if drop {
			changed = true
			continue
		}
		kept = append(kept, d)
	}
	s.Devices = kept
	return changed
}

// applyRevokes drops the devices listed in revoke.json.
func (h *Hub) applyRevokes() {
	b, err := os.ReadFile(revokePath())
	if err != nil {
		return
	}
	var ids []string
	_ = json.Unmarshal(b, &ids)
	h.mu.Lock()
	changed := dropDevices(h.stored, ids)
	h.mu.Unlock()
	_ = os.Remove(revokePath())
	if changed {
		h.saveStored()
		h.changed()
	}
}

// hasDevice tells whether a token (by its hash) still belongs to a paired device.
func (h *Hub) hasDevice(hash string) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, d := range h.stored.Devices {
		if subtle.ConstantTimeCompare([]byte(d.TokenSHA256), []byte(hash)) == 1 {
			return true
		}
	}
	return false
}

// fromInternet tells a request that came through Tailscale Funnel: tailscaled, on this computer, marks it with
// Tailscale-Funnel-Request and removes that header from anything else, so the mark can't be faked from outside.
func fromInternet(r *http.Request) bool {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	ip := net.ParseIP(host)
	return err == nil && ip != nil && ip.IsLoopback() && r.Header.Get("Tailscale-Funnel-Request") != ""
}

// PutInternet sets what a tablet may do through the internet.
func PutInternet(readOnly bool) error {
	return update(func(c *Config) error { c.InternetReadOnly = readOnly; return nil })
}
