//go:build bubbleflow_pending

// Command bubbleflow is the project's command-line interface.
//
// It has three subcommands:
//
//	bubbleflow demo             run the built-in demo editor
//	bubbleflow render <file>    render a flow file to the terminal
//	bubbleflow serve --addr     serve the editor over SSH
//
// The build tag is temporary. It is removed once the `render` and `tea`
// packages land — see cmd/bubbleflow/README.md.
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/charmbracelet/fang"
	"github.com/spf13/cobra"
)

// version is the CLI's version. It is overridden at build time with
//
//	-ldflags "-X main.version=$(git describe --tags)"
var version = "dev"

func main() {
	if err := fang.Execute(context.Background(), rootCommand(), fang.WithVersion(version)); err != nil {
		os.Exit(1)
	}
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

// fatal prints an error and exits.
func fatal(err error) {
	fmt.Fprintln(os.Stderr, "bubbleflow:", err)
	os.Exit(1)
}
