// Package cli wires t-dev's commands together.
//
// Each tool lives in its own file (or package) and exposes a constructor that
// returns a *cobra.Command; adding a tool means adding it to the list in
// NewRootCmd.
package cli

import (
	"github.com/spf13/cobra"
)

// NewRootCmd builds the t-dev root command with every tool registered.
func NewRootCmd() *cobra.Command {
	root := &cobra.Command{
		Use:           "t-dev",
		Short:         "Terminal tools for planning, developing and deploying software",
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	root.AddCommand(
		newVersionCmd(),
	)
	return root
}
