package app

import (
	"database/sql"
	"meliocool/go-restapi/helper"
)

func NewDB() *sql.DB {
	db, err := sql.Open("mysql", "root:M3l1io0805@tcp(localhost:3306)/restapi-database")
	helper.PanicIfError(err)

	return db
}
