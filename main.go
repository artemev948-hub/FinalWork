package main

import (
	"FinalWork/pkg/api"
	"FinalWork/pkg/db"
	"log"
	"net/http"
	"os"
)

func main() {
	webDir := "./web"
	port := os.Getenv("TODO_PORT")
	if port == "" {
		port = "7540"
	}
	dbFile := os.Getenv("TODO_DBFILE")
	if dbFile == "" {
		dbFile = "scheduler.db"
	}
	err := db.Init(dbFile)
	if err != nil {
		log.Fatal(err)
	}
	api.Init()
	http.Handle("/", http.FileServer(http.Dir(webDir)))
	err = http.ListenAndServe(":"+port, nil)
	if err != nil {
		log.Print(err)
	}
}
