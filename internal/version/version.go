// Package version embeds the release version shared by local and tagged builds.
package version

import (
	_ "embed"
	"strings"
)

//go:embed VERSION
var raw string

// Current returns the provider version without the Git tag's v prefix.
func Current() string { return strings.TrimSpace(raw) }
