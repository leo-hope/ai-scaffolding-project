// Package dubbo contains framework-agnostic Dubbo registration contracts.
package dubbo

type Registry interface {
	Register(name string, service any) error
}
