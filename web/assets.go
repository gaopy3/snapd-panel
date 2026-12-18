// Package web embeds the browser assets in the Snapd Panel binary.
package web

import "embed"

//go:embed *.html *.svg *.css *.js
var Assets embed.FS
