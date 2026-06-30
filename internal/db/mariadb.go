package db

import (
	"database/sql"
	"fmt"
	"mdbtool/internal/config"

	_ "github.com/go-sql-driver/mysql"
)

func Init(cfg *config.Config) (*sql.DB, error) {

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/", cfg.UserName, cfg.Password, cfg.Host, cfg.Port)
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}
	if err := db.Ping(); err != nil {
		return nil, err
	}
	return db, nil

}
