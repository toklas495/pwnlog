package main

import (
	"fmt"
	"os"

	"github.com/toklas495/pwnlog/internal/cli"
)

func main() {
	if err := cli.Run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "pwnlog: "+err.Error())
		os.Exit(1)
	}
}
