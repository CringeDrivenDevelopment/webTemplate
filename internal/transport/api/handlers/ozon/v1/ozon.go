package v1

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"github.com/CringeDrivenDevelopment/webTemplate/internal/service"
	"github.com/CringeDrivenDevelopment/webTemplate/internal/service/auth"
	"github.com/CringeDrivenDevelopment/webTemplate/internal/service/ozon"
	"github.com/CringeDrivenDevelopment/webTemplate/internal/transport/api/dto"
)

type Ozon struct {
	ozonService service.OzonService
}

func NewOzon(ozonService *ozon.Service, router *echo.Echo, authService *auth.Service) *Ozon {
	result := &Ozon{ozonService: ozonService}

	router.GET("/api/v1/ozon/scrape", result.scrape, authService.GetMiddleware())

	return result
}

// scrape godoc
// @Summary      Scrape Ozon PVZ
// @Description  Получить данные по точке на карте Ozon
// @Tags         ozon
// @Accept       json
// @Produce      json
// @Param        lat query number true "Latitude"
// @Param        lon query number true "Longitude"
// @Success      200  {object}  dto.CreationAvailabilityResponse
// @Failure      400  {object}  dto.ApiError
// @Failure      401  {object}  dto.ApiError
// @Failure      500  {object}  dto.ApiError
// @Router       /api/v1/ozon/scrape [get]
func (h *Ozon) scrape(echoCtx echo.Context) error {
	var req dto.ScrapeRequest
	if err := echoCtx.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	if req.Lat == 0 || req.Lon == 0 {
		return echo.NewHTTPError(http.StatusBadRequest, "lat and lon are required")
	}

	ctx := echoCtx.Request().Context()

	res, err := h.ozonService.Scrape(ctx, req.Lat, req.Lon)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	return echoCtx.JSON(http.StatusOK, res)
}
