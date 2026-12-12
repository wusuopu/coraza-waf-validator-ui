package web

import "embed"

//go:embed index.html styles.css js/*.js
var Assets embed.FS
