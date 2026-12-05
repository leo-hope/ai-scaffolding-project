// Package grpc contains framework-agnostic gRPC registration contracts.
package grpc

type Registrar interface {
	Register(service any)
}
