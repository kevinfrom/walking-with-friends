package web

import (
	"os"
	"strconv"
	"walking-with-friends/internal/shared/config"
)

const defaultPort = 8080

type Config interface {
	config.Config
	Port() int
	DatabaseURL() string
}

type envConfig struct {
	debug       bool
	port        int
	databaseURL string
}

func (c envConfig) Debug() bool {
	return c.debug
}
func (c envConfig) Port() int {
	return c.port
}
func (c envConfig) DatabaseURL() string {
	return c.databaseURL
}

// ConfigFromEnv parses environment variables. Call it once, from main.
func ConfigFromEnv() Config {
	c := envConfig{
		port:        defaultPort,
		databaseURL: os.Getenv("DATABASE_URL"),
	}
	c.debug, _ = strconv.ParseBool(os.Getenv("DEBUG"))
	if port, err := strconv.Atoi(os.Getenv("WEB_PORT")); err != nil {
		c.port = port
	}
	return c
}
