// Package commonconfig contains configuration-provider contracts.
package commonconfig

type Loader interface {
	String(string) string
}
