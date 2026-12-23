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
	app.Usage = "Run a loopback demo or start the MySQL user service"
	app.Action = func(c *cli.Context) error {
		if c.NArg() != 0 {
			return cli.ShowCommandHelp(c, c.Args().First())
		}
		return userservice.Demo("127.0.0.1:8010")
	}
	app.Commands = []cli.Command{
		userservice.DemoCommand,
		userservice.Command,
	}

	if err := app.Run(os.Args); err != nil {
		log.Fatal(err)
	}
}
