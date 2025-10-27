package handler

import (
	. "micro-service/pkg/auth"
	"micro-service/pkg/service"
	"net/http"

	"github.com/golang-jwt/jwt/v5"
	echojwt "github.com/labstack/echo-jwt/v4"
	"github.com/labstack/echo/v4"
)

type Handler struct {
	services *service.Service
}

func NewHandler(s *service.Service) *Handler {
	return &Handler{services: s}
}

func (h *Handler) InitRoutes() *echo.Echo {
	e := echo.New()
	e.POST("/sign-in", func(c echo.Context) error {
		return h.services.Auth.SingIn(c)
	})

	e.POST("/sign-up", func(c echo.Context) error {
		return h.services.Auth.SingUp(c)
	})

	authGroup := e.Group("/auth")
	authGroup.Use(echojwt.WithConfig(echojwt.Config{
		SigningKey: []byte(GetJWTSecret()),
		NewClaimsFunc: func(c echo.Context) jwt.Claims {
			return new(Claims)
		},
		ErrorHandler: JWTErrorChecker,
	}))
	authGroup.Use(h.AuthMiddleware)

	authGroup.GET("/me", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]interface{}{})
	})

	authGroup.POST("/upload", func(c echo.Context) error {
		return h.UploadData(c)
	})

	authGroup.GET("/sync", func(c echo.Context) error {
		return h.SyncData(c)
	})

	authGroup.DELETE("/del-url", func(c echo.Context) error {
		return h.DelUrl(c)
	})
	return e
}
