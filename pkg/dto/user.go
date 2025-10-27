package dto

import "golang.org/x/crypto/bcrypt"

type User struct {
	Id       int    `json:"-" db:"id"`
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type GetUser struct {
	Id    int    `json:"-" db:"id"`
	Email string `json:"email" binding:"required"`
}

func LoadTestUser() *User {
	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("test"), 8)
	return &User{Password: string(hashedPassword), Email: "Test user"}
}
