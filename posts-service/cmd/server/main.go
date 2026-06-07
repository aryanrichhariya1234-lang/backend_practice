package main

import (
	"log"
	"os"

	"github.com/aryanrichhariya1234-lang/backend-practice/posts-service/internal/config"
)

func main() {
	port := os.Getenv("PORT")

	config.ConnectDB()

	log.Println("Server starting on port", port)

}
