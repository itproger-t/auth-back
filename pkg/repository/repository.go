package repository

import (
	"github.com/bwmarrin/snowflake"
	"github.com/jmoiron/sqlx"
)

type Repository struct {
	Auth      *AuthRepository
	VideoLink *VideoLinkRepository
}

func NewRepository(db *sqlx.DB, snowflakeGen *snowflake.Node) *Repository {
	return &Repository{
		Auth:      NewAuth(db, snowflakeGen),
		VideoLink: NewVideoLink(db, snowflakeGen),
	}
}
