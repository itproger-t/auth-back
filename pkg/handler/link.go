package handler

import (
	"github.com/labstack/echo/v4"
)

func (h *Handler) UploadData(c echo.Context) error {
	return h.services.VideoLink.UploadData(c)
}

func (h *Handler) SyncData(c echo.Context) error {
	return h.services.VideoLink.SyncDBData(c)
}

func (h *Handler) DelUrl(c echo.Context) error {
	return h.services.VideoLink.DelUrl(c)
}
