package main

import (
	"final/pkg/api"
	"final/pkg/db"
	"final/pkg/server"
	"fmt"
	"os"
)

func main() {
	dbFile := "scheduler.db"
	_, err := os.Stat(dbFile)
	if os.IsNotExist(err) {
		fmt.Println("Database file does not exist, initializing a new database.")
	} else if err != nil {
		fmt.Printf("Error checking database file: %v\n", err)
		return
	}

	db.Init("scheduler.db")
	api.Init()
	server.Init()
}
