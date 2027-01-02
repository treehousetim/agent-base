// Package agentbase holds the instruction files that the base command
// installs into projects.
package agentbase

import "embed"

// Files holds base.md, start.md and every module. A new module folder
// must be added to the pattern below.
//
//go:embed base.md start.md lang/*.md stack/*.md area/*.md skills/*.md kit/*.md
var Files embed.FS
