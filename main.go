package main

import (
	"Sprint-Thirthteen-Final/pkg/datab"
	"Sprint-Thirthteen-Final/pkg/server"
	"log"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	if err := datab.Init("./scheduler.db"); err != nil {
		log.Fatalf("database error: %s", err)
	}
	defer datab.Close()

	server.Server()

}
