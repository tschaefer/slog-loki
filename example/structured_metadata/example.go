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

	// With slogloki.RemoveAttrsConverter and HandleRecordsWithMetadata enabled, attributes are not sent as labels, thus
	// allowing to log high-cardinality metadata without impacting performance.
	o := slogloki.Option{
		HandleRecordsWithMetadata: true,
		Converter:                 slogloki.RemoveAttrsConverter,
		Level:                     slog.LevelDebug,
		Client:                    client,
	}
	logger := slog.New(o.NewLokiHandler())

	// Attributes added via WithAttrs are always sent as labels to Loki.
	logger = logger.With("release", "v1.0.0")
	// This will send the "span_id", a high cardinality value, as structured metadata, not as a label.
	//
	// More about structured metadata in Loki:
	// https://grafana.com/docs/loki/latest/get-started/labels/structured-metadata/
	logger.Error("A message with structured metadata", slog.String("span_id", "1234567"))

	client.Close()
}
