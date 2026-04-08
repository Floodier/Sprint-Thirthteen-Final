package api

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"Sprint-Thirthteen-Final/pkg/datab"
)

// TaskHandler handles requests for single task operations
// GET /api/task?id=123 - get task by ID
// POST /api/task - add new task
// PUT /api/task - update task
// DELETE /api/task?id=123 - delete task by ID
func TaskHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		addTaskHandler(w, r)
	case http.MethodGet:
		// GET /api/task?id=123 - get by ID
		if r.URL.Query().Get("id") != "" {
			idTaskHandler(w, r)
		} else {
			writeJSON(w, map[string]string{"error": "Missing task id"}, http.StatusBadRequest)
		}
	case http.MethodPut:
		updateTaskHandler(w, r)
	case http.MethodDelete:
		deleteTaskHandler(w, r)
	default:
		writeJSON(w, map[string]string{"error": "Method not allowed"}, http.StatusMethodNotAllowed)
	}
}

// TasksHandler handles requests for tasks list
// GET /api/tasks?limit=10&search=text - get tasks list
func TasksHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, map[string]string{"error": "Method not allowed"}, http.StatusMethodNotAllowed)
		return
	}
	getTasksHandler(w, r)
}

// POST requests to add a new task
func addTaskHandler(w http.ResponseWriter, r *http.Request) {
	// Deserialize JSON request body
	var task datab.Task
	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		writeJSON(w, map[string]string{"error": "Invalid JSON format"}, http.StatusBadRequest)
		return
	}

	// Validate required title field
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

	// Add task to database
	id, err := datab.AddTask(&task)
	if err != nil {
		writeJSON(w, map[string]string{"error": "Database error: " + err.Error()}, http.StatusInternalServerError)
		return
	}

	// Return success response with task ID
	writeJSON(w, map[string]string{"id": strconv.FormatInt(id, 10)}, http.StatusOK)
}

// Handles GET requests to retrieve tasks. Optional "limit" query parameter (10)
func getTasksHandler(w http.ResponseWriter, r *http.Request) {
	limit := 10
	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = l
		}
	}

	search := r.URL.Query().Get("search")

	var tasks []datab.Task
	var err error

	if search != "" {
		// Using search
		tasks, err = datab.SearchTasks(search, limit)
	} else {
		// No search
		tasks, err = datab.GetTasks(limit)
	}

	if err != nil {
		writeJSON(w, map[string]string{"error": "Database error: " + err.Error()}, http.StatusInternalServerError)
		return
	}

	if tasks == nil {
		tasks = []datab.Task{}
	}

	writeJSON(w, map[string]interface{}{
		"tasks": tasks,
	}, http.StatusOK)
}

// Handles DELETE requests to remove a task by ID
func deleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	// Get task ID from query parameter
	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		writeJSON(w, map[string]string{"error": "Missing task id"}, http.StatusBadRequest)
		return
	}

	// Parse task ID as int64
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		writeJSON(w, map[string]string{"error": "Invalid task id format"}, http.StatusBadRequest)
		return
	}

	// Delete task from database
	if err := datab.DeleteTask(id); err != nil {
		if strings.Contains(err.Error(), "not found") {
			writeJSON(w, map[string]string{"error": err.Error()}, http.StatusNotFound)
		} else {
			writeJSON(w, map[string]string{"error": "Database error: " + err.Error()}, http.StatusInternalServerError)
		}
		return
	}

	// Return empty JSON on success
	writeJSON(w, map[string]string{}, http.StatusOK)
}

// Sends a JSON response with the specified status code
func writeJSON(w http.ResponseWriter, data interface{}, statusCode int) {
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(data)
}
