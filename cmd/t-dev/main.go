// Command t-dev is a set of terminal tools for planning, developing and deploying software.
package main

import (
	"fmt"
	"os"

	"github.com/omerawwad/t/internal/cli"
)

func main() {
	if err := cli.NewRootCmd().Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "t-dev:", err)
		os.Exit(1)
	}
}
