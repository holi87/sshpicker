package main

import (
	"os"

	"github.com/grzegorzholak/sshpick/internal/cli"
)

func main() {
	os.Exit(cli.Execute())
}
