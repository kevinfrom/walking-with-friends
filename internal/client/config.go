package client

import (
	"fmt"
	"os"
	"strconv"
	"walking-with-friends/internal/shared/config"
	"walking-with-friends/internal/shared/utils"
)

type Config interface {
	config.Config
	ServerAddr() string
	Name() string
}

type envConfig struct {
	debug      bool
	serverAddr string
	name       string
}

func (c envConfig) Debug() bool {
	return c.debug
}
func (c envConfig) ServerAddr() string {
	return c.serverAddr
}
func (c envConfig) Name() string {
	return c.name
}

// ConfigFromEnv parses environment variables. Call it once from main.
func ConfigFromEnv() Config {
	c := envConfig{
		debug:      false,
		serverAddr: fmt.Sprintf("localhost:%d", utils.DefaultPort),
		name:       "",
	}
	if debug, _ := strconv.ParseBool(os.Getenv("DEBUG")); debug {
		c.debug = debug
	}
	if serverAddr := os.Getenv("SERVER_ADDR"); serverAddr != "" {
		c.serverAddr = serverAddr
	}
	if name := os.Getenv("NAME"); name != "" {
		c.name = name
	}
	return c
}
