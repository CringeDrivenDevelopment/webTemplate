package metrics

import (
	"context"
	"time"

	"github.com/go-faster/errors"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetricgrpc"
	"go.opentelemetry.io/otel/sdk/metric"
)

const (
	defaultTimeout = 5 * time.Second
)

var (
	exporter *otlpmetricgrpc.Exporter

	meterProvider *metric.MeterProvider
)

func InitProvider(ctx context.Context, endpoint string, interval time.Duration) error {
	var err error
	exporter, err = otlpmetricgrpc.New(
		ctx,
		otlpmetricgrpc.WithEndpoint(endpoint),
		otlpmetricgrpc.WithInsecure(),
		otlpmetricgrpc.WithTimeout(defaultTimeout),
	)
	if err != nil {
		return errors.Wrap(err, "failed to create metrics exporter")
	}

	meterProvider = metric.NewMeterProvider(
		metric.WithReader(
			metric.NewPeriodicReader(
				exporter,
				metric.WithInterval(interval),
			),
		),
	)

	otel.SetMeterProvider(meterProvider)

	return nil
}

func GetMeterProvider() *metric.MeterProvider {
	return meterProvider
}

func Shutdown(ctx context.Context) error {
	if meterProvider == nil && exporter == nil {
		return nil
	}

	var err error
	if meterProvider != nil {
		err = meterProvider.Shutdown(ctx)
		if err != nil {
			return errors.Wrap(err, "failed to shutdown meter provider")
		}
	}
	if exporter != nil {
		err = exporter.Shutdown(ctx)
		if err != nil {
			return errors.Wrap(err, "failed to shutdown exporter")
		}
	}

	return nil
}
