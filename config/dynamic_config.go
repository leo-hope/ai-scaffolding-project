package config

import "sync"

var dynamicStore = struct {
	sync.RWMutex
	values map[string]DynamicConfig
}{values: make(map[string]DynamicConfig)}

// InitDynamicConfig initializes dynamic configuration. Wire a Nacos listener here.
func InitDynamicConfig() error { return Current().Validate() }

// SetDynamicConfig updates one named configuration snapshot.
func SetDynamicConfig(name string, value DynamicConfig) {
	dynamicStore.Lock()
	defer dynamicStore.Unlock()
	dynamicStore.values[name] = value
}

// DynamicConfigOf gets one named configuration snapshot.
func DynamicConfigOf(name string) (DynamicConfig, bool) {
	dynamicStore.RLock()
	defer dynamicStore.RUnlock()
	value, ok := dynamicStore.values[name]
	return value, ok
}
