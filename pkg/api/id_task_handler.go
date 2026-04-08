package api

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"Sprint-Thirthteen-Final/pkg/datab"
)

// idTaskHandler handles GET requests to retrieve a single task by ID
func idTaskHandler(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		writeJSON(w, map[string]string{"error": "Missing task id"}, http.StatusBadRequest)
		return
	}

	task, err := datab.GetTaskByID(idStr)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			writeJSON(w, map[string]string{"error": err.Error()}, http.StatusNotFound)
		} else if strings.Contains(err.Error(), "invalid task id") {
			writeJSON(w, map[string]string{"error": err.Error()}, http.StatusBadRequest)
		} else {
			writeJSON(w, map[string]string{"error": "Database error: " + err.Error()}, http.StatusInternalServerError)
		}
		return
	}

	writeJSON(w, task, http.StatusOK)
}

// updateTaskHandler handles PUT requests to update an existing task
func updateTaskHandler(w http.ResponseWriter, r *http.Request) {
	// Deserialize JSON request body
	var task datab.Task
	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		writeJSON(w, map[string]string{"error": "Invalid JSON format"}, http.StatusBadRequest)
		return
	}

	// Validate required fields
	if task.ID == "" {
		writeJSON(w, map[string]string{"error": "Task id is required"}, http.StatusBadRequest)
		return
	}

	if task.Title == "" {
		writeJSON(w, map[string]string{"error": "Title is required"}, http.StatusBadRequest)
		return
	}

	// Validate and adjust the date
	now := time.Now()
	if err := checkDate(&task, now); err != nil {
		writeJSON(w, map[string]string{"error": err.Error()}, http.StatusBadRequest)
		return
	}

	// Update task in database
	err := datab.UpdateTask(&task)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			writeJSON(w, map[string]string{"error": err.Error()}, http.StatusNotFound)
		} else if strings.Contains(err.Error(), "invalid task id") {
			writeJSON(w, map[string]string{"error": err.Error()}, http.StatusBadRequest)
		} else {
			writeJSON(w, map[string]string{"error": "Database error: " + err.Error()}, http.StatusInternalServerError)
		}
		return
	}

	// Return success response
	writeJSON(w, map[string]string{"id": task.ID}, http.StatusOK)
}
