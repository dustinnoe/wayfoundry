// Package web embeds the offline static web UI assets for WayFoundry-UI.
package web

import "embed"

// Assets holds the embedded HTML, CSS, and JavaScript assets served at "/".
//
//go:embed index.html viewer.css viewer.js
var Assets embed.FS
