// Command base installs agent-base modules into a project's AGENTS.md.
package main

import (
	"fmt"
	"os"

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
	os.Exit(app.Run(os.Args[1:]))
}
