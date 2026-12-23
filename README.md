# go-template

[English](README.en.md) · [go-start](https://github.com/Martindeeepdark/go-start)

一个可运行的 Go DDD 示例。用同一套 Handler、应用服务和领域逻辑体验内存与 MySQL 两种存储方式。

## 本地体验

需要 Go 1.25.4 或更高版本。首次运行会下载公开 Go 模块。无需 MySQL、Docker 或云账号。

```bash
go run ./cmd
```

另开终端创建一个用户。成功时返回 HTTP 201 和自增 ID。

```bash
curl -i -H 'Content-Type: application/json' -d '{"username":"demo","email":"demo@example.org","phone":"13000000000","password":"test-only"}' http://127.0.0.1:8010/users
```

演示只监听本机，退出即清空数据。端口占用时运行 `go run ./cmd demo --port 8090`。健康检查为 `GET /health`。运行 `go test ./...` 验证接口。

## 架构

```
cmd/                        # 入口 & 依赖注入
  main.go
  userservice/command.go
configs/                    # 配置加载（viper）
build/                      # Dockerfile / docker-compose
infrastructure/             # 基础设施实现（DB、缓存、第三方）
internal/
  application/user/         # 应用服务层：用例编排
  domain/user/
    entity/                 # 领域实体 & Value Object
    repository/             # 仓储接口（interface）
    service/                # 领域服务
  model/                    # GORM model（与 entity 隔离）
  server/
    http.go                 # HTTP Server（graceful shutdown）
    handler/                # Interface 层：处理请求、调用 application
```

依赖方向只有一个：**外 → 内**

```
handler → application → domain ← infrastructure
```

`infrastructure` 实现 `domain/repository` 定义的接口，domain 层不感知任何基础设施细节。

---

## 理念

**骨架，不是全家桶。**

日志用什么、中间件怎么写、缓存怎么设计——这些是业务决策，不是模板该替你做的事。信 `slog` 就用 `slog`，觉得 `zap` 快就用 `zap`，模板不干涉。

骨架只解决一件事：**告诉你代码应该放在哪里，依赖应该怎么流动。**

配置遵循单一原则，本地用 `configs/config.yaml`，容器用 `configs/config.docker.yaml`，不混用环境变量。

---

## DDD 参考

| 层 | 目录 | 职责 |
|----|------|------|
| Interface 层 | `internal/server/handler/` | 接收外部请求，调用 application，返回响应 |
| Application 层 | `internal/application/` | 用例编排，不含业务规则 |
| Domain 层 | `internal/domain/` | 业务规则、实体、Value Object、仓储接口 |
| Infrastructure 层 | `infrastructure/` | 实现仓储接口，对接 DB / 缓存 / 第三方 |

**Value Object 示范**：`entity.Email`、`entity.Phone` 是有行为的类型，不是裸字符串。

**依赖倒置示范**：`domain/repository` 定义接口，`infrastructure` 实现它，domain 层永远不 import infrastructure。

**防腐层**：第三方 SDK、外部 HTTP 调用统一收在 `infrastructure/` 下，domain 层通过接口调用，隔离外部变化。

---

## 使用 MySQL

```bash
# 先配置 configs/config.yaml，准备数据库和 user 表
make run SVC=user-service

# 容器运行
docker compose -f build/docker-compose.yml up

# 构建镜像
make docker-build
```

---

## 结语

DDD 不是银弹，也不是所有项目都需要它。

但当你的业务逻辑开始变得复杂，当你发现数据库字段的改动在扩散到每一层，当你想替换 ORM 却发现牵一发动全身——那时候这份骨架里的每一条分层规则都会有它的意义。

希望这个模板能帮你少走一些弯路。

## CI、镜像与通知

项目首次提交即可运行 Go 测试与 Docker 构建。PR 只做验证，不登录仓库、不推送、不回写、不发通知。无凭据的本地构建和 PR 使用公开基础镜像。配置 IMAGE_REGISTRY 发布时，默认从该仓库的 <前缀>dev 命名空间拉取 base-go:1.25 与 base-alpine:3.21，可通过 GO_IMAGE 和 RUNTIME_IMAGE 覆盖。镜像以 UID 10001 运行，配置文件从外部只读挂载，示例见 build/docker-compose.yml。

在 GitHub Actions 的 Variables 和 Secrets 中按需开启以下功能。不要在 Git 中存储凭据。

| 用途 | Variables | Secrets |
| --- | --- | --- |
| 推送镜像 | IMAGE_REGISTRY 为不含协议的仓库域名，IMAGE_NAMESPACE_PREFIX 为命名空间前缀（例如 team-），IMAGE_NAME 默认取仓库名，需小写 | ACR_USERNAME、ACR_PASSWORD |
| 发布时使用私有基础镜像 | GO_IMAGE、RUNTIME_IMAGE 填同一仓库的完整镜像引用，如 registry.example.org/team-dev/base-go:1.25 和 registry.example.org/team-dev/base-alpine:3.21 | 复用镜像登录凭据 |
| 更新部署仓 | DEPLOY_REPOSITORY 为 owner/repo，DEPLOY_PROJECT 默认为镜像名 | DEPLOY_TOKEN 仅授予部署仓内容读写 |
| 通知 | 可独立开启任一或两种 | CI_WEBHOOK 接收 JSON，FEISHU_WEBHOOK 接收飞书卡片，均用 HTTPS |

main 推送到 dev，v 开头的标签推送到 test，手动运行可选 prod。示例镜像为 registry.example.org/team-dev/orders:sha-<commit>。启用部署后，仅在镜像推送成功时更新部署仓 main 的 <项目>/apps/overlays/<环境>/kustomization.yaml。缺少目录或凭据会报错。通知中的 deploy 表示回写结果，集群同步由 CD 负责。

通用 Webhook 请求样例

```json
{"service":"orders","environment":"dev","sha":"abc123","tag":"sha-abc123","image":"","build":"success","publish":"skipped","deploy":"skipped","url":"https://github.com/example/orders/actions/runs/1"}
```

本地构建可传 `make docker-build BUILD_ARGS="--build-arg GO_IMAGE=golang:1.25 --build-arg RUNTIME_IMAGE=alpine:3.21"`。部署时需保证挂载的配置对 UID 10001 可读。

## 部署探针

示例服务监听 8010，健康探针为 GET /health。在部署仓中选择 ddd 配置，挂载只读配置到 /app/configs/config.docker.yaml。user-service 子命令需要可访问的 MySQL，镜像内不包含数据库配置。
