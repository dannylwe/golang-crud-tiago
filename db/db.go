package db

import (
	"database/sql"
	"fmt"
	"log"

	"github.com/go-sql-driver/mysql"
	_ "github.com/mattn/go-sqlite3"
)

func NewMySQLStorage(cfg mysql.Config) (*sql.DB, error) {
	db, err := sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		log.Fatal("unable to connect to databse")
	}
	initMySQLStorage(db)
	return db, nil
}

func NewSQLiteDB(dbName string) (*sql.DB, error) {
	// file, err := os.Create(fmt.Sprintf("./%s.db", dbName)) // Create SQLite file
	// if err != nil {
	// 	log.Fatal(err.Error())
	// }
	// file.Close()
	db, err := sql.Open("sqlite3", fmt.Sprintf("./%s.db", dbName))
	if err != nil {
		log.Fatal("not able to start sqlite db", err)
	}

	// sqlStmt := `
	// CREATE TABLE IF NOT EXISTS api (
	// id INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
	// title TEXT
	// );`
	// _, err = db.Exec(sqlStmt)
	// if err != nil {
	// 	log.Fatalf("Error creating table: %q: %s\n", err, sqlStmt) // Log an error if table creation fails
	// }
	return db, nil
}
