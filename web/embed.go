package web

import (
	"embed"

	"worklog/assets"
)

//go:embed index.html *.css *.js icon.svg
var Assets embed.FS

var Icon = assets.Icon
