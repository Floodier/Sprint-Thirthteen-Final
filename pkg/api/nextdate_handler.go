package api

import (
	"net/http"
	"time"
)

func NextDateHandler(w http.ResponseWriter, r *http.Request) {
	// Allow only GET requests
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Get query parameters
	now := r.FormValue("now")
	date := r.FormValue("date")
	repeat := r.FormValue("repeat")

	// Validate required parameters
	if now == "" || date == "" {
		http.Error(w, "Missing required parameters: now and date", http.StatusBadRequest)
		return
	}

	// Parse now date
	nowTime, err := time.Parse(DateFormat, now)
	if err != nil {
		http.Error(w, "Invalid now date format", http.StatusBadRequest)
		return
	}

	// Call NextDate function
	nextDate, err := NextDate(nowTime, date, repeat)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Return result as plain text (as expected by tests)
	w.Header().Set("Content-Type", "text/plain")
	w.Write([]byte(nextDate))
}
