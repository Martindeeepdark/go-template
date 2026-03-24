package userservice

import (
	"github.com/urfave/cli"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"

	"go-template/configs"
	"go-template/infrastructure"
	application "go-template/internal/application/user"
	"go-template/internal/domain/user/service"
	"go-template/internal/server"
	"go-template/internal/server/handler"
)

var Command = cli.Command{
	Name:  "user-service",
	Usage: "start user service",
	Flags: []cli.Flag{
		cli.StringFlag{
			Name:  "config, c",
			Value: "configs/config.yaml",
			Usage: "path to config file",
		},
	},
	Action: func(c *cli.Context) error {
		return start(c.String("config"))
	},
}

func start(configPath string) error {
	v, err := configs.Load(configPath)
	if err != nil {
		panic(err)
	}

	db, err := gorm.Open(mysql.Open(v.GetString("data.database.source")), &gorm.Config{})
	if err != nil {
		panic(err)
	}

	repo := infrastructure.NewUserRepository(db)
	userSvc := service.NewUserService(repo)
	appSvc := application.NewAppService(userSvc)
	userHandler := handler.NewUserHandler(appSvc)

	srv := server.NewHTTPServer(v.GetString("server.http.addr"))
	srv.Register(userHandler)
	return srv.Start()
}
