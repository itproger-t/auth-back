package handler

import (
	. "micro-service/pkg/auth"
	"micro-service/pkg/dto"
	"net/http"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/labstack/echo/v4"
)

func (h *Handler) AuthMiddleware(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		if c.Get("user") == nil {
			return echo.NewHTTPError(http.StatusUnauthorized, "Missing or invalid token")
		}
		u := c.Get("user").(*jwt.Token)
		claims := u.Claims.(*Claims)
		var user dto.User
		var err error
		if user, err = h.services.Auth.GetUser(claims.Email); err != nil {
			return echo.NewHTTPError(http.StatusUnauthorized, "Missing or invalid token")
		}
		c.Set(UserCntx, user.Id)
		if time.Until(time.Unix(claims.ExpiresAt.Unix(), 0)) < 15*time.Minute {
			refreshTokenHeader := c.Request().Header.Get("Refresh-Token")
			if refreshTokenHeader == "" {
				return echo.NewHTTPError(http.StatusUnauthorized, "Missing Refresh Token")
			}

			refreshClaims := &Claims{}
			tkn, err := jwt.ParseWithClaims(refreshTokenHeader, refreshClaims, func(token *jwt.Token) (interface{}, error) {
				return []byte(GetRefreshJWTSecret()), nil
			})
			if err != nil || !tkn.Valid {
				return echo.NewHTTPError(http.StatusUnauthorized, "Invalid Refresh Token")
			}

			tokens, err := GenerateTokens(dto.User{Email: refreshClaims.Email})
			if err != nil {
				return echo.NewHTTPError(http.StatusInternalServerError, "Failed to generate tokens")
			}

			return c.JSON(http.StatusOK, tokens)
		}

		return next(c)
	}
}
