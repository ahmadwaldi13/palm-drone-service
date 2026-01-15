package main

import (
	"log"
	"net/http"

	"palm-drone-service/internal/transport"
)

func main() {
	router := transport.BuildRouter()

	log.Println("server running on :8080")
	log.Fatal(http.ListenAndServe(":8080", router))
}
