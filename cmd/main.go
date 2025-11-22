package main

import (
	"context"

	"go.uber.org/fx"
	"go.uber.org/fx/fxevent"
	"go.uber.org/zap"

	"github.com/CringeDrivenDevelopment/webTemplate/internal/infra"
	"github.com/CringeDrivenDevelopment/webTemplate/internal/metrics"
	"github.com/CringeDrivenDevelopment/webTemplate/internal/repository"
	userRepo "github.com/CringeDrivenDevelopment/webTemplate/internal/repository/user"
	"github.com/CringeDrivenDevelopment/webTemplate/internal/service/auth"
	"github.com/CringeDrivenDevelopment/webTemplate/internal/service/ozon"
	"github.com/CringeDrivenDevelopment/webTemplate/internal/service/user"
	"github.com/CringeDrivenDevelopment/webTemplate/internal/service/yandex"
	authV1 "github.com/CringeDrivenDevelopment/webTemplate/internal/transport/api/handlers/auth/v1"
	ozonV1 "github.com/CringeDrivenDevelopment/webTemplate/internal/transport/api/handlers/ozon/v1"
	yandexV1 "github.com/CringeDrivenDevelopment/webTemplate/internal/transport/api/handlers/yandex/v1"
	"github.com/CringeDrivenDevelopment/webTemplate/internal/transport/api/middlewares"
	metricsLib "github.com/CringeDrivenDevelopment/webTemplate/pkg/metrics"
)

// @title           Backend API
// @version         1.0
// @securityDefinitions.apikey Bearer
// @in header
// @name Authorization
// @description "Type 'Bearer TOKEN' to correctly set the API Key"
func main() {
	// TODO: log db requests
	// TODO: add tracing, logging and metrics
	ctx := context.Background()

	cfg, err := infra.NewConfig()
	if err != nil {
		panic(err)
	}

	logger, err := infra.NewLogger(cfg)
	if err != nil {
		panic(err)
	}

	err = metricsLib.InitProvider(ctx, cfg.OTLPCollectorEndpoint, cfg.OTLPCollectorInterval)
	if err != nil {
		panic(err)
	}
	defer func() {
		if cerr := metricsLib.Shutdown(ctx); cerr != nil {
			logger.Error("Failed to shutdown metrics provider", zap.Error(cerr))
		}
	}()

	fx.New(
		fx.Supply(logger.Zap, logger, cfg),
		fx.Provide(
			// REST API
			infra.NewEcho,
			middlewares.NewLogger,
			authV1.NewAuth,
			yandexV1.NewYandex,
			ozonV1.NewOzon,

			// services and infra
			infra.NewPostgresConnection,
			fx.Annotate(
				userRepo.New,
				fx.As(new(repository.UserRepository)),
			),
			yandex.NewService,
			user.NewService,
			auth.NewService,
			ozon.NewService,
		),

		fx.WithLogger(func(log *zap.Logger) fxevent.Logger {
			defer func(Zap *zap.Logger) {
				err := Zap.Sync()
				if err != nil {
					println(err)
				}
			}(logger.Zap)

			return &fxevent.ZapLogger{Logger: logger.Zap}
		}),

		// need each of controllers, to register them
		// no need to call infra, apis and services, they're deps, started automatically
		fx.Invoke(metrics.InitMetrics, func(auth *authV1.Auth) {}, func(yandex *yandexV1.Yandex) {}, func(ozon *ozonV1.Ozon) {}),
	).Run()
}
