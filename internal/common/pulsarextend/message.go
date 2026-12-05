// Package pulsarextend contains small Pulsar-independent message helpers.
package pulsarextend

type Message struct {
	Key  string
	Data []byte
}
