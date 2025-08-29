package app

import (
	"database/sql"
	"github.com/joho/godotenv"
	"meliocool/go-restapi/helper"
	"os"
)

func NewDB() *sql.DB {
	if err := godotenv.Load(); err != nil {
		panic("failed to load .env: " + err.Error())
	}
	db, err := sql.Open("mysql", os.Getenv("DB_DSN"))
	helper.PanicIfError(err)

	return db
}
