# timewheel-starter/fx

基于 `go.uber.org/fx` 的时间轮 starter，实现 `gocfg-load-module/fx` 的 `GoCfgModule` 接口，按配置创建多个命名 `*timewheel.TimeWheel` 并注入到 Fx 容器。

命名规则：`name:"timewheel.<id>"`

推荐在 goredis / mysql 之后加载：`AfterDeps()`（`WithIndex(11)`）。

可选钩子：

```go
timewheelstarterfx.ProvideCallback(func(key string, value any) { ... })
timewheelstarterfx.ProvideOnLoaded(func(module, id string, item map[string]string) { ... })
```

进程退出时通过 `fx.Lifecycle` OnStop 调用 `TimeWheel.Stop()` 并从注册表移除。
