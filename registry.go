package timewheel_starter

import (
	"sync"

	"github.com/kordar/timewheel"
)

var (
	mu      sync.RWMutex
	wheels  = map[string]*timewheel.TimeWheel{}
)

// Provide 将 TimeWheel 注册到本地命名注册表。
func Provide(id string, tw *timewheel.TimeWheel) {
	if id == "" || tw == nil {
		return
	}
	mu.Lock()
	defer mu.Unlock()
	wheels[id] = tw
}

// Get 按 id 获取已初始化的 TimeWheel。
func Get(id string) *timewheel.TimeWheel {
	mu.RLock()
	defer mu.RUnlock()
	return wheels[id]
}

// Has 检查指定 id 的实例是否已初始化。
func Has(id string) bool {
	return Get(id) != nil
}

// Remove 从注册表移除实例（不调用 Stop）。
func Remove(id string) {
	mu.Lock()
	defer mu.Unlock()
	delete(wheels, id)
}
