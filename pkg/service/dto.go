package service

type UserDTO struct {
	Email    string `json:"email" form:"email" query:"email"`
	Password string `json:"password" form:"password" query:"password"`
}

type LinkDTO struct {
	Id      int    `json:"id" db:"id"`
	Name    string `json:"name" binding:"required"`
	Link    string `json:"link" binding:"required"`
	Archive bool   `json:"archive" binding:"required"`
}
