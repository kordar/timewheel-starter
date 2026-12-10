package timewheel_starter

import (
	"log/slog"

	"go.uber.org/fx"
)

const (
	// RecommendedLoadIndex 建议在 goredis/mysql starter（通常 WithIndex 1~2）之后加载。
	RecommendedLoadIndex = 11
)

// OnLoadedHook 实例加载完成后的回调。
type OnLoadedHook struct {
	Fn func(moduleName string, itemId string, item map[string]string)
}

// CallbackHook 全局任务触发回调。
type CallbackHook struct {
	Fn func(key string, value any)
}

// ErrorHandlerHook 持久化/恢复错误回调。
type ErrorHandlerHook struct {
	Fn func(err error)
}

// ProvideOnLoaded 注册实例加载完成回调。
// 优先级低于 ModuleConfig.OnLoaded / WithOnLoaded。
func ProvideOnLoaded(fn func(moduleName string, itemId string, item map[string]string)) fx.Option {
	return fx.Provide(func() OnLoadedHook {
		return OnLoadedHook{Fn: fn}
	})
}

// ProvideCallback 注册全局任务回调。
// 优先级低于 ModuleConfig.Callback / WithCallback。
func ProvideCallback(fn func(key string, value any)) fx.Option {
	return fx.Provide(func() CallbackHook {
		return CallbackHook{Fn: fn}
	})
}

// ProvideErrorHandler 注册持久化错误回调。
// 未提供时 starter 默认打 slog.Error。
func ProvideErrorHandler(fn func(err error)) fx.Option {
	return fx.Provide(func() ErrorHandlerHook {
		return ErrorHandlerHook{Fn: fn}
	})
}

func defaultErrorHandler(err error) {
	if err == nil {
		return
	}
	slog.Error("timewheel persist/recover error", "err", err)
}
