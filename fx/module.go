package timewheel_starter

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	gocfgmodulefx "github.com/kordar/gocfg-load-module/fx/v2"
	goframeworkgoredis "github.com/kordar/goframework-goredis"
	goframeworkgormmysql "github.com/kordar/goframework-gorm-mysql"
	"github.com/kordar/timewheel"
	timewheelgorm "github.com/kordar/timewheel-gorm"
	timewheelredis "github.com/kordar/timewheel-redis"
	timewheelstarter "github.com/kordar/timewheel-starter"
	"github.com/spf13/cast"
	"go.uber.org/fx"
)

// InstanceConfig 单个 timewheel 实例配置。
type InstanceConfig struct {
	ID             string
	Interval       time.Duration
	Slots          int
	Layers         int
	PersistTimeout time.Duration
	Store          string // "", "memory", "redis", "gorm"
	RedisID        string
	RedisPrefix    string
	MysqlID        string
	Table          string
	Shards         int
	AutoMigrate    bool
}

// ModuleConfig timewheel 模块配置。
type ModuleConfig struct {
	Instances []InstanceConfig
	OnLoaded  func(moduleName string, itemId string, item map[string]string)
	Callback  func(key string, value any)
}

type cfgModule struct {
	name     string
	index    int
	onLoaded func(moduleName string, itemId string, item map[string]string)
	callback func(key string, value any)
}

var _ gocfgmodulefx.GoCfgModule = cfgModule{}
var _ gocfgmodulefx.GoCfgIndex = cfgModule{}

// Option 配置 StarterModule。
type Option func(*cfgModule)

// WithIndex 设置加载优先级。
func WithIndex(index int) Option {
	return func(s *cfgModule) {
		s.index = index
	}
}

// WithOnLoaded 设置实例加载完成后的回调。
func WithOnLoaded(fn func(moduleName string, itemId string, item map[string]string)) Option {
	return func(s *cfgModule) {
		s.onLoaded = fn
	}
}

// WithCallback 设置默认全局任务回调（可被 ProvideCallback 覆盖）。
func WithCallback(fn func(key string, value any)) Option {
	return func(s *cfgModule) {
		s.callback = fn
	}
}

// AfterDeps 设置推荐加载优先级，确保在 goredis/mysql 之后初始化。
func AfterDeps() Option {
	return WithIndex(RecommendedLoadIndex)
}

// StarterModule 返回可注册到 gocfg-load-module/fx 的 timewheel 模块适配器。
// name 对应配置段名称，例如 "timewheel" → [timewheel] / [timewheel.xxx]。
func StarterModule(name string, opts ...Option) gocfgmodulefx.GoCfgModule {
	c := &cfgModule{name: name, index: RecommendedLoadIndex}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

func (m cfgModule) Name() string {
	return m.name
}

func (m cfgModule) Index() int {
	return m.index
}

func (m cfgModule) Load(data any) []fx.Option {
	slog.Info("Module Load Complete", "module", "timewheel-starter(fx)")
	cfg := buildModuleConfig(data)
	if cfg.OnLoaded == nil {
		cfg.OnLoaded = m.onLoaded
	}
	if cfg.Callback == nil {
		cfg.Callback = m.callback
	}
	return []fx.Option{
		Module(cfg),
	}
}

type provideParams struct {
	fx.In

	LC               fx.Lifecycle
	ModuleCfg        ModuleConfig
	OnLoadedHook     OnLoadedHook     `optional:"true"`
	CallbackHook     CallbackHook     `optional:"true"`
	ErrorHandlerHook ErrorHandlerHook `optional:"true"`
}

// Module 返回一个 fx.Option，按配置初始化并注册所有 timewheel 实例。
// 每个实例以 `name:"timewheel.<id>"` 的命名标签注册到 fx 容器。
func Module(config ModuleConfig) fx.Option {
	providers := make([]any, 0, len(config.Instances))
	for _, ic := range config.Instances {
		cfg := ic
		providers = append(providers,
			fx.Annotate(
				func(p provideParams) (*timewheel.TimeWheel, error) {
					return provideTimeWheel(p, cfg)
				},
				fx.ResultTags(fmt.Sprintf(`name:"timewheel.%s"`, cfg.ID)),
			),
		)
	}

	return fx.Module("timewheel-starter",
		fx.Supply(config),
		fx.Provide(providers...),
	)
}

// ---------- 配置解析 ----------

func buildModuleConfig(data any) ModuleConfig {
	cfg := ModuleConfig{
		Instances: make([]InstanceConfig, 0),
	}

	section := cast.ToStringMap(data)
	if len(section) == 0 {
		return cfg
	}

	// 单实例模式：[timewheel] id = "xxx"
	if section["id"] != nil {
		id := cast.ToString(section["id"])
		if id != "" {
			cfg.Instances = append(cfg.Instances, parseInstanceConfig(id, section))
		}
		return cfg
	}

	// 多实例模式：[timewheel.xxx]
	for id, raw := range section {
		v := cast.ToStringMap(raw)
		instID := id
		if explicit := cast.ToString(v["id"]); explicit != "" {
			instID = explicit
		}
		cfg.Instances = append(cfg.Instances, parseInstanceConfig(instID, v))
	}

	return cfg
}

func parseInstanceConfig(id string, section map[string]any) InstanceConfig {
	return InstanceConfig{
		ID:             id,
		Interval:       parseDuration(section["interval"]),
		Slots:          cast.ToInt(section["slots"]),
		Layers:         cast.ToInt(section["layers"]),
		PersistTimeout: parseDuration(section["persist_timeout"]),
		Store:          strings.ToLower(strings.TrimSpace(cast.ToString(section["store"]))),
		RedisID:        cast.ToString(section["redis_id"]),
		RedisPrefix:    cast.ToString(section["redis_prefix"]),
		MysqlID:        cast.ToString(section["mysql_id"]),
		Table:          cast.ToString(section["table"]),
		Shards:         cast.ToInt(section["shards"]),
		AutoMigrate:    parseBool(section["auto_migrate"]),
	}
}

func parseDuration(v any) time.Duration {
	if v == nil {
		return 0
	}
	switch x := v.(type) {
	case time.Duration:
		return x
	case int, int64, float64:
		// 纯数字按秒解释
		n := cast.ToInt64(x)
		if n <= 0 {
			return 0
		}
		return time.Duration(n) * time.Second
	default:
		s := strings.TrimSpace(cast.ToString(v))
		if s == "" {
			return 0
		}
		d, err := time.ParseDuration(s)
		if err != nil {
			return 0
		}
		return d
	}
}

func parseBool(v any) bool {
	switch value := v.(type) {
	case bool:
		return value
	case string:
		switch strings.ToLower(strings.TrimSpace(value)) {
		case "1", "true", "yes", "y", "on", "enabled":
			return true
		default:
			return false
		}
	default:
		return cast.ToBool(v)
	}
}

// ---------- 实例初始化 ----------

func provideTimeWheel(p provideParams, cfg InstanceConfig) (*timewheel.TimeWheel, error) {
	if cfg.ID == "" {
		return nil, fmt.Errorf("timewheel-starter: instance id cannot be empty")
	}

	if existing := timewheelstarter.Get(cfg.ID); existing != nil {
		slog.Info("timewheel instance already initialized, reuse", "id", cfg.ID)
		return existing, nil
	}

	cfg = normalizeInstanceConfig(cfg)

	store, err := buildStore(cfg)
	if err != nil {
		return nil, err
	}

	callback := p.ModuleCfg.Callback
	if callback == nil && p.CallbackHook.Fn != nil {
		callback = p.CallbackHook.Fn
	}
	errorHandler := p.ErrorHandlerHook.Fn
	if errorHandler == nil {
		errorHandler = defaultErrorHandler
	}

	opts := []timewheel.Option{
		timewheel.WithInterval(cfg.Interval),
		timewheel.WithSlots(cfg.Slots),
		timewheel.WithLayers(cfg.Layers),
		timewheel.WithErrorHandler(errorHandler),
	}
	if cfg.PersistTimeout > 0 {
		opts = append(opts, timewheel.WithPersistTimeout(cfg.PersistTimeout))
	}
	if callback != nil {
		opts = append(opts, timewheel.WithCallback(callback))
	}
	if store != nil {
		opts = append(opts, timewheel.WithStore(store))
	}

	tw := timewheel.New(opts...)
	timewheelstarter.Provide(cfg.ID, tw)
	timewheelstarter.ProvideStore(cfg.ID, store)

	onLoaded := p.ModuleCfg.OnLoaded
	if onLoaded == nil && p.OnLoadedHook.Fn != nil {
		onLoaded = p.OnLoadedHook.Fn
	}
	if onLoaded != nil {
		onLoaded("timewheel-starter", cfg.ID, map[string]string{
			"id":              cfg.ID,
			"interval":        cfg.Interval.String(),
			"slots":           cast.ToString(cfg.Slots),
			"layers":          cast.ToString(cfg.Layers),
			"store":           cfg.Store,
			"redis_id":        cfg.RedisID,
			"redis_prefix":    cfg.RedisPrefix,
			"mysql_id":        cfg.MysqlID,
			"table":           cfg.Table,
			"shards":          cast.ToString(cfg.Shards),
			"auto_migrate":    cast.ToString(cfg.AutoMigrate),
			"persist_timeout": cfg.PersistTimeout.String(),
		})
	}

	p.LC.Append(fx.Hook{
		OnStop: func(ctx context.Context) error {
			tw.Stop()
			timewheelstarter.Remove(cfg.ID)
			slog.Info("timewheel instance stopped", "id", cfg.ID)
			return nil
		},
	})

	slog.Info("timewheel instance initialized",
		"id", cfg.ID,
		"interval", cfg.Interval,
		"slots", cfg.Slots,
		"layers", cfg.Layers,
		"store", cfg.Store,
	)
	return tw, nil
}

func normalizeInstanceConfig(cfg InstanceConfig) InstanceConfig {
	if cfg.Interval <= 0 {
		cfg.Interval = time.Second
	}
	if cfg.Slots <= 0 {
		cfg.Slots = 60
	}
	if cfg.Layers <= 0 {
		cfg.Layers = 3
	}
	if cfg.PersistTimeout <= 0 {
		cfg.PersistTimeout = 3 * time.Second
	}
	switch cfg.Store {
	case "memory", "noop", "none":
		cfg.Store = ""
	}
	if cfg.Store == "redis" && cfg.RedisPrefix == "" {
		cfg.RedisPrefix = "timewheel:" + cfg.ID + ":"
	}
	if cfg.Store == "gorm" {
		if cfg.Table == "" {
			// 按实例隔离表前缀，避免多实例共享同一组分表
			cfg.Table = "timewheel_task_" + cfg.ID
		}
		if cfg.Shards <= 0 {
			cfg.Shards = 8
		}
	}
	return cfg
}

func buildStore(cfg InstanceConfig) (timewheel.Store, error) {
	switch cfg.Store {
	case "", "memory":
		return nil, nil
	case "redis":
		if cfg.RedisID == "" {
			return nil, fmt.Errorf("timewheel-starter: instance %q store=redis requires redis_id", cfg.ID)
		}
		if !goframeworkgoredis.HasRedisInstance(cfg.RedisID) {
			return nil, fmt.Errorf(
				"timewheel-starter: redis instance %q is required for timewheel instance %q; register goredis-starter/fx first with WithIndex lower than timewheel (e.g. goredis=1, timewheel=%d)",
				cfg.RedisID, cfg.ID, RecommendedLoadIndex,
			)
		}
		rdb := goframeworkgoredis.GetRedisClient(cfg.RedisID)
		if rdb == nil {
			return nil, fmt.Errorf("timewheel-starter: redis instance %q is nil", cfg.RedisID)
		}
		return timewheelredis.New(rdb, timewheelredis.WithPrefix(cfg.RedisPrefix))
	case "gorm":
		if cfg.MysqlID == "" {
			return nil, fmt.Errorf("timewheel-starter: instance %q store=gorm requires mysql_id", cfg.ID)
		}
		if !goframeworkgormmysql.HasMysqlInstance(cfg.MysqlID) {
			return nil, fmt.Errorf(
				"timewheel-starter: mysql instance %q is required for timewheel instance %q; register mysql-starter/fx first with WithIndex lower than timewheel (e.g. mysql=2, timewheel=%d)",
				cfg.MysqlID, cfg.ID, RecommendedLoadIndex,
			)
		}
		db := goframeworkgormmysql.GetMysqlDB(cfg.MysqlID)
		if db == nil {
			return nil, fmt.Errorf("timewheel-starter: mysql instance %q is nil", cfg.MysqlID)
		}
		store, err := timewheelgorm.New(db,
			timewheelgorm.WithTable(cfg.Table),
			timewheelgorm.WithShards(cfg.Shards),
		)
		if err != nil {
			return nil, err
		}
		if cfg.AutoMigrate {
			if err := store.AutoMigrate(); err != nil {
				return nil, fmt.Errorf("timewheel-starter: auto_migrate for %q: %w", cfg.ID, err)
			}
		}
		return store, nil
	default:
		return nil, fmt.Errorf("timewheel-starter: unsupported store %q for instance %q (want redis|gorm|memory|\"\")", cfg.Store, cfg.ID)
	}
}

// HasTimeWheelInstance 检查 timewheel 实例是否已初始化。
func HasTimeWheelInstance(id string) bool {
	return timewheelstarter.Has(id)
}

// GetTimeWheel 按 id 获取已初始化的 TimeWheel。
func GetTimeWheel(id string) *timewheel.TimeWheel {
	return timewheelstarter.Get(id)
}

// ListTimeWheelIDs 返回已初始化实例 id。
func ListTimeWheelIDs() []string {
	return timewheelstarter.IDs()
}

// GetTimeWheelStore 返回实例对应 Store（可能为 nil）。
func GetTimeWheelStore(id string) timewheel.Store {
	return timewheelstarter.GetStore(id)
}
