package userservice

import (
	"fmt"
	"log"
	"net"

	"github.com/urfave/cli"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"

	"go-template/configs"
	"go-template/infrastructure"
	application "go-template/internal/application/user"
	"go-template/internal/domain/user/repository"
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
		return fmt.Errorf("user-service: %w", err)
	}

	db, err := gorm.Open(mysql.Open(v.GetString("data.database.source")), &gorm.Config{})
	if err != nil {
		return fmt.Errorf("user-service: %w", err)
	}

	return newServer(v.GetString("server.http.addr"), infrastructure.NewUserRepository(db)).Start()
}

var DemoCommand = cli.Command{
	Name:  "demo",
	Usage: "run a local in-memory API without MySQL",
	Flags: []cli.Flag{cli.IntFlag{Name: "port", Value: 8010}},
	Action: func(c *cli.Context) error {
		port := c.Int("port")
		if port < 1 || port > 65535 {
			return fmt.Errorf("port must be between 1 and 65535")
		}
		return Demo(fmt.Sprintf("127.0.0.1:%d", port))
	},
}

func Demo(addr string) error {
	host, _, err := net.SplitHostPort(addr)
	if err != nil || !net.ParseIP(host).IsLoopback() {
		return fmt.Errorf("demo requires a loopback address")
	}
	log.Printf("Local demo at http://%s · GET /health · POST /users · data resets on exit", addr)
	return newServer(addr, infrastructure.NewMemoryUserRepository()).Start()
}

func newServer(addr string, repo repository.UserRepository) *server.HTTPServer {
	userSvc := service.NewUserService(repo)
	appSvc := application.NewAppService(userSvc)
	userHandler := handler.NewUserHandler(appSvc)

	srv := server.NewHTTPServer(addr)
	srv.Register(userHandler)
	return srv
}
