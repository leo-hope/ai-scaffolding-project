package config

// Component startup order. Add infrastructure before traffic-entry components.
const (
	Configuration = 360 + iota
	Database
	Redis
	RPC
	ScheduledTask
	GRPCServer
	PulsarConsumer
)
