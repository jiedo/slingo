package web

import "embed"

//go:embed index.html viewer3d.html audio.js gamepad.js
var FS embed.FS
