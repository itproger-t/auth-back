package service

import "micro-service/pkg/repository"

type Service struct {
	Auth      *AuthService
	VideoLink *LinkService
}

func NewService(rp *repository.Repository) *Service {
	return &Service{
		Auth:      NewAuthService(rp.Auth),
		VideoLink: NewLinkService(rp.VideoLink),
	}
}
