package database

import (
	"fmt"

	"github.com/bwmarrin/snowflake"
	_ "github.com/jackc/pgx/v5"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"
	"github.com/spf13/viper"
)

type Config struct {
	UserName string
	Password string
	Host     string
	Port     int
	DBName   string
	SSLMode  string
}

func NewConfig() *Config {
	return &Config{
		UserName: viper.GetString("db.username"),
		Password: viper.GetString("db.password"),
		Host:     viper.GetString("db.host"),
		Port:     viper.GetInt("db.port"),
		DBName:   viper.GetString("db.dbname"),
		SSLMode:  viper.GetString("db.sslmode"),
	}
}

func NewStorage(c Config) (*sqlx.DB, error) {
	const op = "storage.config.NewStorage"
	db, err := sqlx.Connect(
		"pgx",
		fmt.Sprintf("user=%s password=%s host=%s port=%d dbname=%s sslmode=%s",
			c.UserName, c.Password, c.Host, c.Port, c.DBName, c.SSLMode,
		),
	)
	if err != nil {
		return nil, err
	}

	// Создаем таблицу, если ее еще нет
	_, err = db.Exec(`
    CREATE TABLE IF NOT EXISTS auth(
        id BIGINT PRIMARY KEY,
        email VARCHAR(256) NOT NULL UNIQUE,
        password VARCHAR(256) NOT NULL);

	CREATE TABLE IF NOT EXISTS link(
		id SERIAL PRIMARY KEY,
		auth_id BIGINT,
		name TEXT NOT NULL,
		link TEXT NOT NULL,
		archive BOOLEAN DEFAULT False,
		FOREIGN KEY (auth_id) REFERENCES auth (id) ON DELETE CASCADE
	);
    `)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return db, nil
}

func SnowFlakeGen(nodeNum int64) (*snowflake.Node, error) {
	node, err := snowflake.NewNode(nodeNum)
	return node, err
}
