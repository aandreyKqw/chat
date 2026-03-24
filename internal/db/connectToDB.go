package db

import (
	"database/sql"
	"log"
	"os"

	_ "github.com/go-sql-driver/mysql"
)

func Connect() *sql.DB {
	db, err := sql.Open("mysql", os.Getenv("DB_AL"))
	if err != nil {
		log.Fatal("соединение не открыто", err)
	}
	if err := db.Ping(); err != nil {
		log.Fatal("ДБ не пингуется", err)
	}
	log.Println("Спинговалось все норм")

	return db
}
