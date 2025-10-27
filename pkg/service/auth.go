package service

import (
	"net/http"

	auth "micro-service/pkg/auth"
	"micro-service/pkg/dto"
	rp "micro-service/pkg/repository"

	"github.com/labstack/echo/v4"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	rp *rp.AuthRepository
}

func NewAuthService(rp *rp.AuthRepository) *AuthService {
	return &AuthService{rp: rp}
}

func (a *AuthService) SingUp(c echo.Context) error {
	u := new(dto.User)
	if err := c.Bind(u); err != nil {
		return c.String(http.StatusBadRequest, "bad request")
	}
	err := a.rp.CreateUser(u)
	if err != nil {
		return c.String(http.StatusBadRequest, "bad request")
	}

	return c.JSON(http.StatusOK, u)
}

func (a *AuthService) SingIn(c echo.Context) error {
	u := new(UserDTO)
	if err := c.Bind(u); err != nil {
		return c.String(http.StatusBadRequest, "bar request")
	}
	user, err := a.rp.GetUser(u.Email)
	if err != nil {
		return c.String(http.StatusBadRequest, "bar request")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(u.Password)); err != nil {
		return echo.NewHTTPError(http.StatusUnauthorized, "Password is incorrect")
	}

	tokens, err := auth.GenerateTokens(user)
	if err != nil {
		return echo.NewHTTPError(http.StatusUnauthorized, "Token is incorrect")
	}
	return c.JSON(http.StatusOK, tokens)
}

func (a *AuthService) GetUser(email string) (dto.User, error) {
	return a.rp.GetUser(email)
}
