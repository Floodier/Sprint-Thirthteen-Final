package datab

import (
	"strconv"
	"time"
)

// Searches tasks by title, comment, or exact date
func SearchTasks(search string, limit int) ([]Task, error) {
	var query string
	var args []interface{}

	// Check if search is a date in format "02.01.2006"
	if isDateSearch(search) {
		// Convert from "02.01.2006" to "20060102"
		date, err := time.Parse("02.01.2006", search)
		if err == nil {
			dateStr := date.Format(DateFormat)
			query = `SELECT id, date, title, comment, repeat FROM scheduler WHERE date = ? ORDER BY date LIMIT ?`
			args = []interface{}{dateStr, limit}
		} else {
			// If parsing fails -> text search
			query = `SELECT id, date, title, comment, repeat FROM scheduler WHERE title LIKE ? OR comment LIKE ? ORDER BY date LIMIT ?`
			searchPattern := "%" + search + "%"
			args = []interface{}{searchPattern, searchPattern, limit}
		}
	} else if search != "" {
		// Text search
		query = `SELECT id, date, title, comment, repeat FROM scheduler WHERE title LIKE ? OR comment LIKE ? ORDER BY date LIMIT ?`
		searchPattern := "%" + search + "%"
		args = []interface{}{searchPattern, searchPattern, limit}
	} else {
		// No search, return all tasks
		query = `SELECT id, date, title, comment, repeat FROM scheduler ORDER BY date LIMIT ?`
		args = []interface{}{limit}
	}

	rows, err := DB.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []Task
	for rows.Next() {
		var task Task
		var id int64
		err := rows.Scan(&id, &task.Date, &task.Title, &task.Comment, &task.Repeat)
		if err != nil {
			return nil, err
		}
		task.ID = strconv.FormatInt(id, 10)
		tasks = append(tasks, task)
	}

	if tasks == nil {
		return []Task{}, nil
	}
	return tasks, nil
}

// Checks if the search string looks like a date in format "02.01.2006"
func isDateSearch(search string) bool {
	if len(search) != 10 {
		return false
	}
	if search[2] != '.' || search[5] != '.' {
		return false
	}
	for i, ch := range search {
		if i == 2 || i == 5 {
			continue
		}
		if ch < '0' || ch > '9' {
			return false
		}
	}
	return true
}
