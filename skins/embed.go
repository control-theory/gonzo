// Package skins embeds the built-in Gonzo color schemes.
package skins

import "embed"

//go:embed *.yaml
var FS embed.FS
