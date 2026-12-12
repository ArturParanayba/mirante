// Package web holds the page served to the iPad.
package web

import (
	"crypto/sha256"
	"embed"
	"encoding/hex"
)

//go:embed index.html app.js manifest.webmanifest icons vendor
var FS embed.FS

// Build is a fingerprint of the page's files: when a new server carries a different page, open tablets reload.
var Build = func() string {
	h := sha256.New()
	for _, f := range []string{"index.html", "app.js"} {
		b, _ := FS.ReadFile(f)
		h.Write(b)
	}
	return hex.EncodeToString(h.Sum(nil))[:12]
}()
