package main

import (
	"log"
	"os"

	"github.com/urfave/cli"

	"go-template/cmd/userservice"
)

func main() {
	app := cli.NewApp()
	app.Name = "go-template"
	app.Commands = []cli.Command{
		userservice.Command,
	}

	if err := app.Run(os.Args); err != nil {
		log.Fatal(err)
	}
}
