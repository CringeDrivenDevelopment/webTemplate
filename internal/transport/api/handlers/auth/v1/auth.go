package v1

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"github.com/CringeDrivenDevelopment/webTemplate/internal/infra"
	"github.com/CringeDrivenDevelopment/webTemplate/internal/service"
	"github.com/CringeDrivenDevelopment/webTemplate/internal/service/auth"
	"github.com/CringeDrivenDevelopment/webTemplate/internal/service/user"
	"github.com/CringeDrivenDevelopment/webTemplate/internal/transport/api/dto"
	"github.com/CringeDrivenDevelopment/webTemplate/pkg/utils"
)

type Auth struct {
	authService service.AuthService
	userService service.UserService
	logger      *infra.Logger
}

// NewAuth - создать новый экземпляр обработчика
func NewAuth(userService *user.Service, authService *auth.Service, logger *infra.Logger, router *echo.Echo) *Auth {
	result := &Auth{
		authService: authService,
		userService: userService,
		logger:      logger,
	}

	router.POST("/api/auth/v1/login", result.login)
	router.POST("/api/auth/v1/register", result.register)

	return result
}

// login godoc
// @Summary      Login
// @Description  Вход в аккаунт
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body body dto.AuthData  true  "Auth data"
// @Success      200  {object}  dto.Token
// @Failure      400  {object}  dto.ApiError
// @Failure      401  {object}  dto.ApiError
// @Failure      500  {object}  dto.ApiError
// @Router       /api/auth/v1/login [post]
func (h *Auth) login(echoCtx echo.Context) error {
	var data dto.AuthData
	if err := echoCtx.Bind(&data); err != nil {
		return err
	}

	ctx := echoCtx.Request().Context()
	h.logger.Info("login: " + data.Email)

	token, err := h.authService.Login(ctx, data.Email, data.Password)
	if err != nil {
		return utils.Convert(err, h.logger)
	}

	tokenData := dto.Token{
		Token: token,
	}
	return echoCtx.JSON(http.StatusOK, tokenData)
}

// register godoc
// @Summary      Register
// @Description  Регистрация
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body body dto.AuthData  true  "Auth data"
// @Success      200  {object}  dto.Token
// @Failure      400  {object}  dto.ApiError
// @Failure      401  {object}  dto.ApiError
// @Failure      500  {object}  dto.ApiError
// @Router       /api/auth/v1/register [post]
func (h *Auth) register(echoCtx echo.Context) error {
	var data dto.AuthData
	if err := echoCtx.Bind(&data); err != nil {
		return err
	}

	ctx := echoCtx.Request().Context()
	h.logger.Info("register: " + data.Email)

	id, err := h.userService.Register(ctx, data.Email, data.Password)
	if err != nil {
		return utils.Convert(err, h.logger)
	}

	token, err := h.authService.GenerateToken(id)
	if err != nil {
		return utils.Convert(err, h.logger)
	}

	tokenData := dto.Token{
		Token: token,
	}
	return echoCtx.JSON(http.StatusOK, tokenData)
}
