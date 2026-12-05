// Package mymoduleb contains domain types for module B.
package mymoduleb

type Feature struct {
	Key     string
	Enabled bool
}

func (f Feature) IsEnabled() bool { return f.Enabled }
