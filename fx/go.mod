module github.com/kordar/timewheel-starter/fx/v2

go 1.26.0

require (
	github.com/kordar/gocfg-load-module/fx/v2 v2.0.0
	github.com/kordar/goframework-goredis v0.1.1
	github.com/kordar/goframework-gorm-mysql v1.1.1
	github.com/kordar/timewheel v0.0.0
	github.com/kordar/timewheel-gorm v0.0.0
	github.com/kordar/timewheel-redis v0.0.0
	github.com/kordar/timewheel-starter v0.0.0
	github.com/spf13/cast v1.10.0
	go.uber.org/fx v1.24.0
)

require (
	github.com/cespare/xxhash/v2 v2.3.0 // indirect
	github.com/go-sql-driver/mysql v1.7.0 // indirect
	github.com/jinzhu/inflection v1.0.0 // indirect
	github.com/jinzhu/now v1.1.5 // indirect
	github.com/kordar/godb v0.1.1 // indirect
	github.com/redis/go-redis/v9 v9.24.1 // indirect
	go.uber.org/atomic v1.12.0 // indirect
	go.uber.org/dig v1.19.0 // indirect
	go.uber.org/multierr v1.10.0 // indirect
	go.uber.org/zap v1.26.0 // indirect
	golang.org/x/sys v0.50.0 // indirect
	golang.org/x/text v0.20.0 // indirect
	gorm.io/driver/mysql v1.5.7 // indirect
	gorm.io/gorm v1.31.2 // indirect
)

replace (
	github.com/kordar/gocfg-load-module/fx/v2 => ../../../../starters/gocfg-load-module/fx
	github.com/kordar/timewheel => ../../timewheel
	github.com/kordar/timewheel-gorm => ../../timewheel-gorm
	github.com/kordar/timewheel-redis => ../../timewheel-redis
	github.com/kordar/timewheel-starter => ../
)
