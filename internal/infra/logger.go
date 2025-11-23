package infra

import (
	"context"
	"fmt"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlplog/otlploggrpc"
	otelLog "go.opentelemetry.io/otel/log"
	otelLogSdk "go.opentelemetry.io/otel/sdk/log"
	"go.opentelemetry.io/otel/sdk/resource"
	semconv "go.opentelemetry.io/otel/semconv/v1.37.0"
	"go.uber.org/fx/fxevent"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var (
	level zap.AtomicLevel
)

type Logger struct {
	Zap *zap.Logger
	*zap.SugaredLogger
	Name string
}

func NewLogger(cfg *Config) (*Logger, error) {
	var l Logger
	l.Name = "main"

	var config zap.Config
	if cfg.Debug {
		config = zap.NewDevelopmentConfig()
		level = zap.NewAtomicLevelAt(zap.DebugLevel)
	} else {
		config = zap.NewProductionConfig()
		level = zap.NewAtomicLevelAt(zap.InfoLevel)
	}

	var cores []zapcore.Core
	consoleCore, err := config.Build(zap.AddCallerSkip(1))
	if err != nil {
		return nil, err
	}
	cores = append(cores, consoleCore.Core())

	if !cfg.Debug {
		otlpCore := createOTLPCore(cfg)
		if otlpCore != nil {
			cores = append(cores, otlpCore)
		}
	}

	log := zap.New(zapcore.NewTee(cores...))
	l.SugaredLogger = log.Sugar()
	l.Zap = log
	return &l, nil
}

func createOTLPCore(cfg *Config) *SimpleOTLPCore {
	otlpLogger, err := createOTLPLogger(cfg)
	if err != nil {
		return nil
	}

	return NewSimpleOTLPCore(otlpLogger, level, cfg)
}

func createOTLPLogger(cfg *Config) (otelLog.Logger, error) {
	ctx := context.Background()

	exporter, err := createOTLPExporter(ctx, cfg.OTLPCollectorEndpoint)
	if err != nil {
		return nil, err
	}

	rs, err := createResource(ctx, cfg)
	if err != nil {
		return nil, err
	}

	provider := otelLogSdk.NewLoggerProvider(
		otelLogSdk.WithResource(rs),
		otelLogSdk.WithProcessor(otelLogSdk.NewBatchProcessor(exporter)),
	)

	return provider.Logger("app"), nil
}

func createResource(ctx context.Context, cfg *Config) (*resource.Resource, error) {
	return resource.New(ctx,
		resource.WithAttributes(
			semconv.ServiceName(cfg.ServiceName),
			attribute.String("env", cfg.ServiceEnvironment),
			attribute.String("inst", cfg.ServiceInstance),
			attribute.String("group", cfg.ServiceGroup),
		),
	)
}

func createOTLPExporter(ctx context.Context, endpoint string) (*otlploggrpc.Exporter, error) {
	return otlploggrpc.New(ctx,
		otlploggrpc.WithEndpoint(endpoint),
		otlploggrpc.WithInsecure(),
	)
}

type ZapFxLogger struct{ *zap.Logger }

func (z *ZapFxLogger) LogEvent(event fxevent.Event) {
	switch e := event.(type) {
	case *fxevent.OnStartExecuting:
		z.Info("fx on start executing",
			zap.String("callee", e.FunctionName),
			zap.String("caller", e.CallerName))

	case *fxevent.OnStartExecuted:
		if e.Err != nil {
			z.Error("fx on start failed",
				zap.String("callee", e.FunctionName),
				zap.Error(e.Err))
		} else {
			z.Info("fx on start succeeded",
				zap.String("callee", e.FunctionName),
				zap.Duration("runtime", e.Runtime))
		}

	default:
		z.Debug("fx event", zap.String("type", fmt.Sprintf("%T", e)))
	}
}

type ZapGooseAdapter struct{ zap *zap.Logger }

func (a *ZapGooseAdapter) Printf(format string, args ...any) {
	a.zap.Sugar().Infof(format, args...)
}

func (a *ZapGooseAdapter) Fatalf(format string, args ...interface{}) {
	a.zap.Sugar().Fatalf(format, args...)
}
