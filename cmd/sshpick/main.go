package main

import (
	"os"

	"github.com/holi87/sshpicker/internal/cli"
)

func main() {
	os.Exit(cli.Execute())
}
