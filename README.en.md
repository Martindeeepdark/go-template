# Go service template

[中文](README.md) · [go-start](https://github.com/Martindeeepdark/go-start)

Run a small DDD service with Go 1.25.4 or newer. The local demo uses the same handlers and domain logic as the MySQL service. Dependencies are downloaded on first use.

```sh
go test ./...
go run ./cmd
```

In a second terminal, try the health probe and create a sample user.

```sh
curl -i http://127.0.0.1:8010/health
curl -i -H 'Content-Type: application/json' -d '{"username":"demo","email":"demo@example.org","phone":"13000000000","password":"test-only"}' http://127.0.0.1:8010/users
```

Expect HTTP 201 and a new ID. Sample data lives in memory until exit. Use `go run ./cmd demo --port 8090` to change the port.

Follow the request from `internal/server/handler` into `internal/application/user` and `internal/domain/user`. The composition root in `cmd/userservice` injects a repository from `infrastructure`.

For MySQL, set up the database and user table, configure configs/config.yaml and run `go run ./cmd user-service`. The container uses this explicit mode. CI publication and GitOps are optional. Keep credentials outside Git.
