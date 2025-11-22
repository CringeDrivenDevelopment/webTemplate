package main

import (
	"backend/internal/clients"
	"backend/internal/clients/ozon"
	"backend/internal/clients/wb"
	"backend/internal/infra"
	"backend/internal/metrics"
	"backend/internal/repository"
	userRepo "backend/internal/repository/user"
	"backend/internal/service"
	"backend/internal/service/auth"
	"backend/internal/service/report"
	"backend/internal/service/user"
	"backend/internal/service/yandex"
	"backend/internal/transport/api/handlers"
	"backend/internal/transport/api/middlewares"
	"go.uber.org/fx"
	"go.uber.org/fx/fxevent"
	"go.uber.org/zap"
)

// @title           Backend API
// @version         1.0
// @securityDefinitions.apikey Bearer
// @in header
// @name Authorization
// @description "Type 'Bearer TOKEN' to correctly set the API Key"
func main() {
	cfg, err := infra.NewConfig()
	if err != nil {
		panic(err)
	}

	logger, err := infra.NewLogger(cfg)
	if err != nil {
		panic(err)
	}

	fx.New(
		fx.Supply(logger.Zap, logger, cfg),
		fx.Provide(
			// REST API
			infra.NewEcho,
			middlewares.NewLogger,
			handlers.NewAuth,
			handlers.NewReport,
			// services and infra
			infra.NewPostgresConnection,
			fx.Annotate(
				userRepo.New,
				fx.As(new(repository.UserRepository)),
			),
			fx.Annotate(
				wb.NewClient,
				fx.As(new(clients.WBClient)),
			),
			fx.Annotate(
				ozon.NewClient,
				fx.As(new(clients.OzonClient)),
			),

			fx.Annotate(
				report.NewService,
				fx.As(new(service.ReportService)),
			),
			fx.Annotate(
				user.NewService,
				fx.As(new(service.UserService)),
			),
			fx.Annotate(
				auth.NewService,
				fx.As(new(service.AuthService)),
			),
			yandex.NewService,
			user.NewService,
			auth.NewService,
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

		fx.Invoke(func(auth *handlers.Auth) {
			// need each of controllers, to register them

			// no need to call infra, apis and services, they're deps, started automatically
		}),
		fx.Invoke(func(reports *handlers.Report) {
			// need each of controllers, to register them

			// no need to call infra, apis and services, they're deps, started automatically
		}),
		// need each of controllers, to register them
		// no need to call infra, apis and services, they're deps, started automatically
		fx.Invoke(metrics.InitMetrics, func(auth *handlers.Auth) {}, func(yandex *handlers.Report) {}),
	).Run()
}
