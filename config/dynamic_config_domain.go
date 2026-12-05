package config

// DynamicConfig is a generic dynamic-configuration payload. Replace or extend it per domain.
type DynamicConfig struct {
	Enabled bool
	Values  map[string]string
}
