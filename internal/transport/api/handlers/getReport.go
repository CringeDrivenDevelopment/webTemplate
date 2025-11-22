package handlers

import (
	"fmt"
	"net/http"

	"github.com/labstack/echo/v4"

	"backend/internal/infra"
	"backend/internal/models"
	"backend/internal/service"
	"backend/internal/service/report"
	"backend/internal/service/user"
	"backend/internal/transport/api/dto"
	"backend/pkg/utils"
)

type Report struct {
	userService   service.UserService
	reportService service.ReportService
	logger        *infra.Logger
}

func NewReport(userService *user.Service, reportService *report.Service, logger *infra.Logger, router *echo.Echo) *Report {
	result := &Report{
		userService:   userService,
		reportService: reportService,
		logger:        logger,
	}

	router.POST("/api/report", result.report)

	return result
}

// report godoc
// @Summary      Report
// @Description  Получить отчет о помещении
// @Tags         report
// @Accept       json
// @Produce      json
// @Param        body body dto.ReportData  true  "Report data"
// @Success      200  {object}  dto.Report
// @Failure      400  {object}  dto.ApiError
// @Failure      401  {object}  dto.ApiError
// @Failure      422  {object}  dto.ApiError
// @Failure      500  {object}  dto.ApiError
// @Router       /api/report [post]
func (h *Report) report(echoCtx echo.Context) error {
	var data dto.ReportData

	if err := echoCtx.Bind(&data); err != nil {
		return err
	}

	ctx := echoCtx.Request().Context()

	var err error
	err = data.Validate()
	if err != nil {

		h.logger.Errorf(fmt.Sprintf("report error: eerror - %s", err.Error()))

		return utils.Convert(err, h.logger)

	}
	report, err := h.reportService.GetReport(ctx, models.Report{
		Longitute: data.Longitude,
		Latitude:  data.Latitude,
		Area:      data.Area,
		// Rent:      data.Rent,
	})
	if err != nil {
		h.logger.Errorf(fmt.Sprintf("report error: error - %s", err.Error()))
		return utils.Convert(err, h.logger)

	}
	return echoCtx.JSON(http.StatusOK, dto.Report{
		WB: dto.WB{
			Profit:          report.WBResult.Profit,
			Reward:          report.WBResult.Reward,
			CanOpen:         report.WBResult.CanOpen,
			SmallArea:       report.WBResult.SmallArea,
			Score:           report.WBResult.Score,
			Recommendations: report.WBResult.Recomendations,
		},
		Ozon: dto.Ozon{
			Profit:          report.OzonResult.Profit,
			Reward:          report.OzonResult.Reward,
			CanOpen:         report.OzonResult.CanOpen,
			SmallArea:       report.OzonResult.SmallArea,
			Score:           report.OzonResult.Score,
			Recommendations: report.OzonResult.Recomendations,
		},
		OptimalRent: report.OptimalRent,
	})
}
