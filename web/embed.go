package web

import "embed"

//go:embed index.html viewer3d.html audio.js gamepad.js chatter_lines.js chatter.js battlefield.js catapult_model.js bunker_model.js
var FS embed.FS
