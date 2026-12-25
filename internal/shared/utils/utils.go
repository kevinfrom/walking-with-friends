package utils

import "time"

const (
	GridSize    = 16
	MaxPlayers  = 4
	MaxName     = 16 // characters
	DefaultPort = 9000
	MaxPacket   = 1500 // read buffer size in bytes

	// Timeout is how long either side waits before treating the other as gone
	Timeout = 5 * time.Second
)
