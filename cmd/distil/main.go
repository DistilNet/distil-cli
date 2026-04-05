package main

import (
	"os"

	"github.com/exec-io/distil-cli/internal/cli"
)

func main() {
	os.Exit(cli.New().Run(os.Args[1:]))
}
