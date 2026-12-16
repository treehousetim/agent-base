// Command base installs agent-base modules into a project's AGENTS.md.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	agentbase "github.com/treehousetim/agent-base"
	"github.com/treehousetim/agent-base/internal/cli"
)

func main() {
	dir, err := os.Getwd()
	if err != nil {
		fmt.Fprintf(os.Stderr, "base: %s\n", err)
		os.Exit(1)
	}
	app := &cli.App{
		Modules: agentbase.Files,
		Version: cli.BuildVersion(),
		Dir:     dir,
		Out:     os.Stdout,
		Err:     os.Stderr,
	}
	// Bold only where it will be shown as bold: a terminal, and on Windows
	// one known to read the codes.
	if info, err := os.Stdout.Stat(); err == nil && info.Mode()&os.ModeCharDevice != 0 {
		app.Bold = os.Getenv("NO_COLOR") == "" && os.Getenv("TERM") != "dumb" &&
			(runtime.GOOS != "windows" || os.Getenv("WT_SESSION") != "")
	}
	if exe, err := os.Executable(); err == nil {
		if real, err := filepath.EvalSymlinks(exe); err == nil {
			app.Releases, app.Exe = cli.Releases, real
		}
	}
	os.Exit(app.Run(os.Args[1:]))
}
