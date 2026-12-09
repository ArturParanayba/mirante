// Package web holds the page served to the iPad.
package web

import "embed"

//go:embed index.html app.js manifest.webmanifest icons vendor
var FS embed.FS
