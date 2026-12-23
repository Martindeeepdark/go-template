package main

import (
	"log"
	"os"
	"path/filepath"

	"github.com/urfave/cli"

	"go-template/cmd/userservice"
)

func main() {
	app := cli.NewApp()
	app.Name = filepath.Base(os.Args[0])
	app.Commands = []cli.Command{
		userservice.Command,
	}

	if err := app.Run(os.Args); err != nil {
		log.Fatal(err)
	}
}
