package v1

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"github.com/CringeDrivenDevelopment/webTemplate/internal/infra"
	"github.com/CringeDrivenDevelopment/webTemplate/internal/service"
	"github.com/CringeDrivenDevelopment/webTemplate/internal/service/auth"
	"github.com/CringeDrivenDevelopment/webTemplate/internal/service/yandex"
	"github.com/CringeDrivenDevelopment/webTemplate/internal/transport/api/dto"
	"github.com/CringeDrivenDevelopment/webTemplate/pkg/utils"
)

type Yandex struct {
	service service.YandexService
	logger  *infra.Logger
}

// NewYandex - создать новый экземпляр обработчика
func NewYandex(service *yandex.Service, logger *infra.Logger, router *echo.Echo, authService *auth.Service) *Yandex {
	result := &Yandex{
		service: service,
		logger:  logger,
	}

	router.POST("/api/yandex/v1/building", result.building, authService.GetMiddleware())

	return result
}

/*
func (h *Yandex) maps(echoCtx echo.Context) error {
	var data dto.YandexMapRequest
	if err := echoCtx.Bind(&data); err != nil {
		return utils.Convert(err, h.logger)
	}

	ctx := echoCtx.Request().Context()

	response, err := h.service.Map(ctx, data)
	if err != nil {
		return utils.Convert(err, h.logger)
	}

	return echoCtx.JSON(200, response)
}
*/

// building godoc
// @Summary      building
// @Description  Получить данные по точке
// @Tags         yandex
// @Accept       json
// @Produce      json
// @Security Bearer
// @Param        body body dto.YandexMapBuildingRequest  true  "Данные по точке"
// @Success      200  {object}  dto.YandexMapBuildingResponse
// @Failure      400  {object}  dto.ApiError
// @Failure      401  {object}  dto.ApiError
// @Failure      500  {object}  dto.ApiError
// @Router       /api/yandex/v1/building [post]
func (h *Yandex) building(echoCtx echo.Context) error {
	var data dto.YandexMapBuildingRequest
	if err := echoCtx.Bind(&data); err != nil {
		return utils.Convert(err, h.logger)
	}

	ctx := echoCtx.Request().Context()

	response, err := h.service.Building(ctx, data)
	if err != nil {
		return utils.Convert(err, h.logger)
	}

	return echoCtx.JSON(http.StatusOK, response)
}
