package main

import (
	"apiSample/cmd/api"
	"apiSample/configs"
	"apiSample/db"
	"fmt"
	"log"

	"github.com/go-sql-driver/mysql"
)

func main() {
	db, err := db.NewMySQLStorage(mysql.Config{
		User:                 configs.Envs.DBUSer,
		Passwd:               configs.Envs.DBPassword,
		Addr:                 configs.Envs.DBAddress,
		DBName:               configs.Envs.DBName,
		AllowNativePasswords: true,
		ParseTime:            true,
		Net:                  "tcp",
	})
	if err != nil {
		log.Fatal("api not able to connect to database")
	}

	// db, err := db.NewSQLiteDB(configs.Envs.DBName)
	// if err != nil {
	// 	log.Fatal(err)
	// }
	defer db.Close()

	server := api.NewAPIServer(fmt.Sprintf(":%v", configs.Envs.Port), db)
	if err := server.Run(); err != nil {
		log.Fatal("unable to start application")
	}
}
