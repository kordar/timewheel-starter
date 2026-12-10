# timewheel-starter

通过配置实例化 [timewheel](https://github.com/kordar/timewheel)，支持多命名实例。Fx 适配见 [`fx/v2`](./fx)。

## 安装

```bash
go get github.com/kordar/timewheel-starter
go get github.com/kordar/timewheel-starter/fx/v2
```

## 快速接入

```go
import (
    gocfgmodulefx "github.com/kordar/gocfg-load-module/fx/v2"
    goredisstarterfx "github.com/kordar/goredis-starter/fx/v2"
    mysqlstarterfx "github.com/kordar/mysql-starter/fx/v2"
    timewheelstarterfx "github.com/kordar/timewheel-starter/fx/v2"
)

gocfgmodulefx.Register(
    goredisstarterfx.StarterModule("goredis", goredisstarterfx.WithIndex(1)),
    mysqlstarterfx.StarterModule("mysql", mysqlstarterfx.WithIndex(2)),
    timewheelstarterfx.StarterModule("timewheel", timewheelstarterfx.AfterDeps()),
)
```

注入：

```go
type MyService struct {
    fx.In
    Sys *timewheel.TimeWheel `name:"timewheel.sys"`
}
```

或通过注册表：

```go
import timewheelstarter "github.com/kordar/timewheel-starter"

tw := timewheelstarter.Get("sys")
ids := timewheelstarter.IDs()
store := timewheelstarter.GetStore("sys") // 可能为 nil；只读审计
```

Fx 也可 `ProvideCallback` / `ProvideErrorHandler`（默认 slog 打持久化错误）。

## 配置

### 多实例

```toml
[timewheel.sys]
interval = "1s"
slots = 60
layers = 3
store = "redis"
redis_id = "sys"
redis_prefix = "timewheel:sys:"

[timewheel.orders]
interval = "100ms"
store = "gorm"
mysql_id = "sys"
table = "timewheel_task"
shards = 8
auto_migrate = true
```

### 单实例

```toml
[timewheel]
id = "default"
interval = "1s"
store = "memory"
```

| 字段 | 说明 |
|------|------|
| `interval` / `slots` / `layers` | 时间轮参数，默认 `1s` / `60` / `3` |
| `persist_timeout` | 单次持久化超时，默认 `3s` |
| `store` | `""` / `memory` / `redis` / `gorm` |
| `redis_id` / `redis_prefix` | Redis 后端；缺省前缀 `timewheel:<id>:` |
| `mysql_id` / `table` / `shards` / `auto_migrate` | GORM 后端；缺省表前缀 `timewheel_task_<id>` |

> 同一 store 命名空间（前缀/表组）只能有一个调度写者；多副本需自行做选主/隔离，否则会重复触发。

## 相关模块

- [timewheel](https://github.com/kordar/timewheel) — 核心调度
- [timewheel-redis](https://github.com/kordar/timewheel-redis) — Redis 持久化
- [timewheel-gorm](https://github.com/kordar/timewheel-gorm) — GORM 持久化
