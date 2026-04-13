package infrastructure

import (
    "database/sql"
    "fmt"
    _ "github.com/lib/pq"
    "go-fiber-crud/configs"
)

func NewPostgres(cfg *configs.Config) (*sql.DB, error) {
    dsn := fmt.Sprintf(
        "host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
        cfg.DBHost,
        cfg.DBPort,
        cfg.DBUser,
        cfg.DBPass,
        cfg.DBName,
    )

    return sql.Open("postgres", dsn)
}