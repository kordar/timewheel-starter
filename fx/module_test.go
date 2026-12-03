package timewheel_starter

import (
	"testing"
	"time"
)

func TestBuildModuleConfigSingle(t *testing.T) {
	cfg := buildModuleConfig(map[string]any{
		"id":       "sys",
		"interval": "500ms",
		"slots":    30,
		"layers":   2,
		"store":    "redis",
		"redis_id": "sys",
	})
	if len(cfg.Instances) != 1 {
		t.Fatalf("expected 1 instance, got %d", len(cfg.Instances))
	}
	inst := cfg.Instances[0]
	if inst.ID != "sys" || inst.Interval != 500*time.Millisecond || inst.Slots != 30 ||
		inst.Layers != 2 || inst.Store != "redis" || inst.RedisID != "sys" {
		t.Fatalf("unexpected instance: %+v", inst)
	}
}

func TestBuildModuleConfigMulti(t *testing.T) {
	cfg := buildModuleConfig(map[string]any{
		"sys": map[string]any{
			"store":        "redis",
			"redis_id":     "sys",
			"redis_prefix": "timewheel:sys:",
		},
		"orders": map[string]any{
			"store":        "gorm",
			"mysql_id":     "sys",
			"table":        "timewheel_task",
			"shards":       8,
			"auto_migrate": "on",
		},
	})
	if len(cfg.Instances) != 2 {
		t.Fatalf("expected 2 instances, got %d", len(cfg.Instances))
	}
	byID := map[string]InstanceConfig{}
	for _, inst := range cfg.Instances {
		byID[inst.ID] = inst
	}
	if byID["sys"].Store != "redis" || byID["sys"].RedisPrefix != "timewheel:sys:" {
		t.Fatalf("unexpected sys: %+v", byID["sys"])
	}
	if byID["orders"].Store != "gorm" || !byID["orders"].AutoMigrate || byID["orders"].Shards != 8 {
		t.Fatalf("unexpected orders: %+v", byID["orders"])
	}
}

func TestNormalizeDefaults(t *testing.T) {
	cfg := normalizeInstanceConfig(InstanceConfig{ID: "x", Store: "redis"})
	if cfg.Interval != time.Second || cfg.Slots != 60 || cfg.Layers != 3 {
		t.Fatalf("unexpected defaults: %+v", cfg)
	}
	if cfg.RedisPrefix != "timewheel:x:" {
		t.Fatalf("expected default redis prefix, got %q", cfg.RedisPrefix)
	}
	cfg2 := normalizeInstanceConfig(InstanceConfig{ID: "y", Store: "gorm"})
	if cfg2.Table != "timewheel_task_y" || cfg2.Shards != 8 {
		t.Fatalf("unexpected gorm defaults: %+v", cfg2)
	}
}

func TestParseDuration(t *testing.T) {
	if d := parseDuration("100ms"); d != 100*time.Millisecond {
		t.Fatalf("got %v", d)
	}
	if d := parseDuration(2); d != 2*time.Second {
		t.Fatalf("got %v", d)
	}
	if d := parseDuration(""); d != 0 {
		t.Fatalf("got %v", d)
	}
}
