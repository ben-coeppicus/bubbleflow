// Command bubbleflow is the project's command-line interface.
//
// It has three subcommands:
//
//	bubbleflow demo             run the built-in demo editor
//	bubbleflow render <file>    render a flow file to the terminal
//	bubbleflow serve --addr     serve the editor over SSH
package main

import (
	"context"
	"os"

	"github.com/spf13/cobra"

	"charm.land/fang/v2"
)

// version is the CLI's version. It is overridden at build time with
//
//	-ldflags "-X main.version=$(git describe --tags)"
var version = "dev"

// commit is the commit the binary was built from. It is overridden at build
// time with
//
//	-ldflags "-X main.commit=$(git rev-parse HEAD)"
var commit = "none"

func main() {
	if err := fang.Execute(context.Background(), rootCommand(), fang.WithVersion(versionString())); err != nil {
		os.Exit(1)
	}
}

// versionString returns the version, with the commit it was built from.
//
// The commit is only shown when it is known: a binary built outside the
// release pipeline has no commit, and saying "none" is more honest than
// showing an empty string.
func versionString() string {
	if commit == "" || commit == "none" {
		return version
	}
	if len(commit) > 7 {
		commit = commit[:7]
	}
	return version + " (" + commit + ")"
}

// rootCommand builds the command tree.
func rootCommand() *cobra.Command {
	root := &cobra.Command{
		Use:   "bubbleflow",
		Short: "A node-based editor for the terminal",
		Long: `bubbleflow is a Go library for building node-based editors, workflow
editors and diagrams inside the terminal.

This command is a thin wrapper around it: a demo editor, a file renderer and
an SSH server.`,
		SilenceUsage: true,
	}

	root.AddCommand(demoCommand())
	root.AddCommand(renderCommand())
	root.AddCommand(serveCommand())

	return root
}
