package main

import (
	"fmt"

	slogloki "github.com/samber/slog-loki/v3"
	loki "github.com/tschaefer/loki-push-client/pkg/client"

	"log/slog"
)

func main() {
	client := loki.NewLokiPushClient("http://localhost:3100/loki/api/v1/push", nil)
	client.TenantID = "xyz"
	if err := client.Start(); err != nil {
		panic(fmt.Sprintf("Failed to start Loki push client: %v", err))
	}

	logger := slog.New(slogloki.Option{Level: slog.LevelDebug, Client: client}.NewLokiHandler())
	logger = logger.With("release", "v1.0.0")

	logger.Error("A message")

	client.Close()
}
