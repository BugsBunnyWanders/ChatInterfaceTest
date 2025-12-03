package main

import (
	"log"

	"github.com/saswat/ghltestround1/internal/db"
	"github.com/saswat/ghltestround1/internal/http"
)

func main() {
	database := db.New()
	defer database.Close()

	r := http.NewRouter(database)
	if err := r.Run(":8081"); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
