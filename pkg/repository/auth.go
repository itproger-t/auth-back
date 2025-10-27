package repository

import (
	"fmt"

	"github.com/bwmarrin/snowflake"
	"github.com/jmoiron/sqlx"
	"golang.org/x/crypto/bcrypt"

	dto "micro-service/pkg/dto"
)

type AuthRepository struct {
	db           *sqlx.DB
	snowflakeGen *snowflake.Node
}

func NewAuth(db *sqlx.DB, snowflakeGen *snowflake.Node) *AuthRepository {
	return &AuthRepository{db: db, snowflakeGen: snowflakeGen}
}

func (u *AuthRepository) CreateUser(user *dto.User) error {
	query := "INSERT INTO Auth (id, email, password) values($1, $2, $3)"
	password, _ := HashPassword(user.Password)
	_, err := u.db.Exec(query, u.snowflakeGen.Generate(), user.Email, password)
	if err != nil {
		fmt.Println(err)
		return err
	}
	return nil
}

func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), 8)
	return string(bytes), err
}

func (u *AuthRepository) GetUser(email string) (dto.User, error) {
	var user dto.User
	query := "SELECT * FROM Auth WHERE email = $1"
	err := u.db.Get(&user, query, email)
	return user, err
}
