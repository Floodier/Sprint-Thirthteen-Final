package api

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"Sprint-Thirthteen-Final/pkg/datab"
)

// DoneTaskHandler handles POST /api/task/done?id=123
// Marks a task as done:
// - If repeat is empty (one-time task): deletes the task
// - If repeat is not empty (recurring task): calculates next date and updates
func DoneTaskHandler(w http.ResponseWriter, r *http.Request) {
	// Allow only POST method
	if r.Method != http.MethodPost {
		writeJSON(w, map[string]string{"error": "Method not allowed"}, http.StatusMethodNotAllowed)
		return
	}

	// Get task ID
	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		writeJSON(w, map[string]string{"error": "Missing task id"}, http.StatusBadRequest)
		return
	}

	// Get task from database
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

	// Parse task ID as int64
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		writeJSON(w, map[string]string{"error": "Invalid task id format"}, http.StatusBadRequest)
		return
	}

	// Check if task is one-time or recurring
	if task.Repeat == "" {
		// One-time task: delete it
		if err := datab.DeleteTask(id); err != nil {
			if strings.Contains(err.Error(), "not found") {
				writeJSON(w, map[string]string{"error": err.Error()}, http.StatusNotFound)
			} else {
				writeJSON(w, map[string]string{"error": "Database error: " + err.Error()}, http.StatusInternalServerError)
			}
			return
		}
	} else {
		// Recurring task: calculate next date
		now := time.Now()
		nextDate, err := NextDate(now, task.Date, task.Repeat)
		if err != nil {
			writeJSON(w, map[string]string{"error": "Failed to calculate next date: " + err.Error()}, http.StatusBadRequest)
			return
		}

		// Update task with next date
		if err := datab.UpdateTaskDate(id, nextDate); err != nil {
			if strings.Contains(err.Error(), "not found") {
				writeJSON(w, map[string]string{"error": err.Error()}, http.StatusNotFound)
			} else {
				writeJSON(w, map[string]string{"error": "Database error: " + err.Error()}, http.StatusInternalServerError)
			}
			return
		}
	}

	// Return success response
	writeJSON(w, map[string]string{}, http.StatusOK)
}
