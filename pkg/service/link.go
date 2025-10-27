package service

import (
	"net/http"

	"micro-service/pkg/dto"
	rp "micro-service/pkg/repository"

	"github.com/labstack/echo/v4"
)

type LinkService struct {
	rp *rp.VideoLinkRepository
}

func NewLinkService(rp *rp.VideoLinkRepository) *LinkService {
	return &LinkService{rp: rp}
}

func (ls *LinkService) AddLink(c echo.Context) error {
	link := new(LinkDTO)
	if err := c.Bind(link); err != nil {
		return c.String(http.StatusBadRequest, "bad request")
	}

	return c.JSON(http.StatusOK, link)
}

func (ls *LinkService) UploadData(c echo.Context) error {
	user_id := c.Get("user-id").(int)
	client_links := []LinkDTO{}
	if err := c.Bind(&client_links); err != nil {
		return c.String(http.StatusBadRequest, "bad request")
	}
	for _, link := range client_links {
		l, err := ls.rp.GetLink(user_id, dto.LinkDTO(link))
		if err != nil || l == nil {
			_ = ls.rp.AddLink(user_id, dto.LinkDTO(link))
		} else {
			ls.rp.UpdateLink(dto.LinkDTO(link), *l)
		}
	}
	return c.JSON(http.StatusOK, "data loaded")
}

func (ls *LinkService) SyncDBData(c echo.Context) error {
	user_id := c.Get("user-id").(int)

	links, err := ls.rp.GetAllLinks(user_id)
	if err != nil {
		return c.JSON(http.StatusBadRequest, "bad request")
	}

	return c.JSON(http.StatusOK, links)
}

func (ls *LinkService) DelUrl(c echo.Context) error {
	type deleteLink struct {
		LinkId int `json:"link_id" form:"link_id" query:"link_id"`
	}

	var link deleteLink
	if err := c.Bind(&link); err != nil {
		return c.String(http.StatusBadRequest, "bad request")
	}

	err := ls.rp.DeleteLink(link.LinkId)
	if err != nil {
		return c.JSON(http.StatusBadRequest, "bad request")
	}

	return c.JSON(http.StatusOK, "delete link")
}
