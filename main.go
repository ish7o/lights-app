package main

import (
	"log"
	"net/http"

	"lights-app/internal/api"
)

func main() {
	router := api.NewRouter()

	log.Println("Starting server on :8080")
	err := http.ListenAndServe(":8080", router)
	if err != nil {
		log.Fatal(err)
	}
}
