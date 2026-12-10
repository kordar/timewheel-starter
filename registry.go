package timewheel_starter

import (
	"sort"
	"sync"

	"github.com/kordar/timewheel"
)

var (
	mu     sync.RWMutex
	wheels = map[string]*timewheel.TimeWheel{}
	stores = map[string]timewheel.Store{}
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

// ProvideStore 注册实例对应的 Store（可为 nil，表示 memory/noop）。
func ProvideStore(id string, store timewheel.Store) {
	if id == "" {
		return
	}
	mu.Lock()
	defer mu.Unlock()
	if store == nil {
		delete(stores, id)
		return
	}
	stores[id] = store
}

// Get 按 id 获取已初始化的 TimeWheel。
func Get(id string) *timewheel.TimeWheel {
	mu.RLock()
	defer mu.RUnlock()
	return wheels[id]
}

// GetStore 按 id 获取已注册的 Store（可能为 nil）。
func GetStore(id string) timewheel.Store {
	mu.RLock()
	defer mu.RUnlock()
	return stores[id]
}

// Has 检查指定 id 的实例是否已初始化。
func Has(id string) bool {
	return Get(id) != nil
}

// IDs 返回已注册实例 id（升序）。
func IDs() []string {
	mu.RLock()
	defer mu.RUnlock()
	ids := make([]string, 0, len(wheels))
	for id := range wheels {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

// Remove 从注册表移除实例（不调用 Stop）。
func Remove(id string) {
	mu.Lock()
	defer mu.Unlock()
	delete(wheels, id)
	delete(stores, id)
}
