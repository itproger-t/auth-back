package dto

type Link struct {
	Id   int    `json:"-" db:"id"`
	Link string `json:"link" binding:"required"`
}

type LinkDTO struct {
	Id      int    `json:"id" db:"id"`
	Name    string `json:"name" db:"name"`
	Link    string `json:"link" db:"link"`
	Archive bool   `json:"archive" db:"archive"`
}
