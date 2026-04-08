package server

import (
	"log"
	"net/http"
	"os"
)

func GetPort() string {
	port := os.Getenv("TODO_PORT")
	if port == "" {
		port = "7540"
		log.Printf("port is not set. using port:%s", port)
	}
	return port
}

func Server() {

	port := GetPort()

	Handlers()

	log.Printf("Server starting on :%s", port)

	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatal(err)
	}
}
