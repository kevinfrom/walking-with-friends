package server

import (
	"os"
	"strconv"
	"walking-with-friends/internal/shared/config"
	"walking-with-friends/internal/shared/utils"
)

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

// ConfigFromFlags parses environment variables. Call it once, from main.
func ConfigFromEnv() Config {
	c := envConfig{
		debug:       false,
		port:        utils.DefaultPort,
		databaseURL: "",
	}
	if debug, _ := strconv.ParseBool(os.Getenv("DEBUG")); debug {
		c.debug = debug
	}
	if port, err := strconv.Atoi(os.Getenv("PORT")); err == nil {
		c.port = port
	}
	if databaseUrl := os.Getenv("DATABASE_URL"); databaseUrl != "" {
		c.databaseURL = databaseUrl
	}
	return c
}
