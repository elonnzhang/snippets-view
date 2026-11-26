// Package plugins holds the Rex and Tern plugins that open snippets-view, so
// that `snippets-view rex install` and `snippets-view tern install` can write
// them from the binary itself.
package plugins

import "embed"

//go:embed rex/init.lua tern/plugin.toml tern/window.luau
var FS embed.FS
