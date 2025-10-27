package repository

import (
	"fmt"
	"micro-service/pkg/dto"

	"github.com/bwmarrin/snowflake"
	"github.com/jmoiron/sqlx"
)

type VideoLinkRepository struct {
	db *sqlx.DB
}

func NewVideoLink(db *sqlx.DB, snowflakeGen *snowflake.Node) *VideoLinkRepository {
	return &VideoLinkRepository{db: db}
}

func (l *VideoLinkRepository) AddLink(user_id int, link dto.LinkDTO) error {
	query := "INSERT INTO Link (auth_id, name, link, archive) values($1, $2, $3, $4);"
	_, err := l.db.Exec(query, user_id, link.Name, link.Link, link.Archive)
	if err != nil {
		return err
	}
	fmt.Println("not error")
	return nil
}

func (l *VideoLinkRepository) UpdateLink(link, origLk dto.LinkDTO) error {
	query := "Update Link Set archive = $1 WHERE id = $2;"
	_, err := l.db.Exec(query, link.Archive, origLk.Id)
	return err
}

func (l *VideoLinkRepository) DeleteLink(link_id int) error {
	query := "Delete FROM Link WHERE id = $1;"
	_, err := l.db.Exec(query, link_id)
	return err
}

func (l *VideoLinkRepository) GetLink(user_id int, lnk dto.LinkDTO) (*dto.LinkDTO, error) {
	var link = new(dto.LinkDTO)
	query := "SELECT id, name, link, archive FROM Link WHERE link = $1 AND auth_id = $2;"
	err := l.db.Get(link, query, lnk.Link, user_id)
	return link, err
}

func (l *VideoLinkRepository) GetAllLinks(user_id int) ([]dto.LinkDTO, error) {
	query := "SELECT id, name, link, archive FROM Link WHERE auth_id = $1"
	var link []dto.LinkDTO
	err := l.db.Select(&link, query, user_id)
	if err != nil || link == nil {
		link = make([]dto.LinkDTO, 0)
	}
	return link, nil
}

func GetLinks(l *VideoLinkRepository, query string) ([]dto.LinkDTO, error) {
	var link []dto.LinkDTO
	err := l.db.Select(&link, query)
	if err != nil {
		return link, err
	}
	return link, nil
}
