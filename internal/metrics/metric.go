package metrics

import (
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/metric"
)

const (
	apiName = "main-api"
)

var meter = otel.Meter(apiName)

var (
	Users metric.Int64Counter
)

func InitMetrics() error {
	var err error

	Users, err = meter.Int64Counter(
		"users",
		metric.WithDescription("amount of login and register requests in total"))
	if err != nil {
		return err
	}

	return nil
}
