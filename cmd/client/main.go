package main

import (
	"os"

	"walking-with-friends/internal/client"
	"walking-with-friends/internal/shared/logging"
)

func main() {
	cfg := client.ConfigFromEnv()
	logger := logging.New(cfg)

	conn, err := client.Dial(cfg, logger)
	if err != nil {
		logger.Error("could not connect", "err", err)
		os.Exit(1)
	}
	err = client.RunUI(conn)
	conn.Close()
	if err != nil {
		logger.Error("client stopped", "err", err)
		os.Exit(1)
	}
}
