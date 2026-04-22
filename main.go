package main

import (
	"fmt"
	"os"
	"todo/cli"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

}

func run() error {
	return cli.Execute(os.Args)
}
