package main

import (
	"final-project/pkg/db"
	"final-project/pkg/server"
)

func main() {
	dbFile := "scheduler.db"
	err := db.Init(dbFile)
	if err != nil {
		panic(err)
	}
	defer db.DB.Close()

	handlers := server.NewHTTPHandlers()
	srv := server.NewHTTPServer(handlers)

	err = srv.StartServer()
	if err != nil {
		panic(err)
	}
}
