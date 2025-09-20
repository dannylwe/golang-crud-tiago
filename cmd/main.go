package main

import (
	"apiSample/cmd/api"
	"apiSample/db"
	"log"

	"github.com/go-sql-driver/mysql"
)

func main() {
	db, err := db.NewMySQLStorage(mysql.Config{
		User:                 "root",
		Passwd:               "password",
		Addr:                 "127.0.0.1:3306",
		DBName:               "test",
		AllowNativePasswords: true,
		ParseTime:            true,
		Net:                  "tcp",
	})
	if err != nil {
		log.Fatal("api not able to connect to database")
	}

	server := api.NewAPIServer(":8080", db)
	if err := server.Run(); err != nil {
		log.Fatal("unable to start application")
	}
}
