package db

import (
	"database/sql"
	"log"
)

func initMySQLStorage(db *sql.DB) {
	err := db.Ping()
	if err != nil {
		log.Fatal(err)
	}
	log.Println("database has successfully connected")
}
