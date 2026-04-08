package server

import (
	"Sprint-Thirthteen-Final/pkg/api"
	"net/http"
)

// registers all HTTP handlers for the server
func Handlers() {

	webDir := "./web"

	// Serve static files from web directory
	http.Handle("/", http.FileServer(http.Dir(webDir)))
	//
	http.Handle("/login.html", http.FileServer(http.Dir(webDir)))

	// Public endpoints (no auth)
	http.HandleFunc("/api/signin", api.SigninHandler)

	// Register API handlers
	// GET - calculate next date
	http.HandleFunc("/api/nextdate", api.NextDateHandler)
	// POST - add new task. GET - get task by ID. PUT - put changes into task
	http.HandleFunc("/api/task", api.TaskHandler)
	// Deleting done task by ID
	http.HandleFunc("/api/task/done", api.DoneTaskHandler)
	// GET - get tasks list
	http.HandleFunc("/api/tasks", api.TasksHandler)
}
