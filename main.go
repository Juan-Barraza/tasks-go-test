package main

import (
	"log"
	"myAppTask/src/config"
	"myAppTask/src/router"
	"net/http"
)

func main() {
	db, err := config.ConectDB()
	if err != nil {
		log.Fatalf("Could not connect to the database: %v", err)
	}

	err = config.CreateTables(db)
	if err != nil {
		log.Fatalf("Could not create tables: %v", err)
	}

	router := router.SetupRouter(db)

	http.ListenAndServe(":8000", router)
}
