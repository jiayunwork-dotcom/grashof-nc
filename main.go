package main

import (
	"os"

	"grashof-nc/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:]))
}
