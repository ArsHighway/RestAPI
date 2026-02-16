package main

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"
)

var (
	users       = make(map[int]User)
	idCounter   = 0
	tasks       = make(map[int]Task)
	taskCounter = 0
)

type User struct {
	ID        int       `json:"id"`
	Email     string    `json:"email"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"craeted_at"`
}

type Task struct {
	ID          int       `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	UserID      int       `json:"user_id"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func UserHandler(w http.ResponseWriter, r *http.Request) {
	var ans []User
	switch {
	case r.Method == http.MethodPost:
		var u User
		if err := json.NewDecoder(r.Body).Decode(&u); err != nil {
			http.Error(w, "Problem with JSON information", http.StatusBadRequest)
			return
		}
		idCounter++
		u.ID = idCounter
		u.CreatedAt = time.Now().UTC()
		users[u.ID] = u
		w.Header().Set("Content-Type", "json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(u)
	case r.Method == http.MethodGet:
		idLink := r.URL.Query().Get("users")
		if idLink != "" {
			id, err := strconv.Atoi(idLink)
			if err != nil {
				http.Error(w, "Invalid id", http.StatusBadRequest)
				return
			}
			u, ok := users[id]
			if !ok {
				http.Error(w, "User not found", http.StatusNotFound)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(u)
			return
		}
		for k := range users {
			ans = append(ans, users[k])
		}
		w.WriteHeader(http.StatusOK)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(ans)
	default:
		http.Error(w, "Method not Allowed", http.StatusMethodNotAllowed)
	}
}

func TaskHandler(w http.ResponseWriter, r *http.Request) {
	var all []Task
	switch {
	case r.Method == http.MethodPost:
		var t Task
		if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
			http.Error(w, "Bad Json", http.StatusBadRequest)
			return
		}
		taskCounter++
		t.ID = taskCounter
		t.CreatedAt = time.Now().UTC()
		tasks[t.ID] = t
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(t)
	case r.Method == http.MethodGet:
		statusTask := r.URL.Query().Get("status")
		//status
		if statusTask != "" {
			var result []Task
			for n := range tasks {
				if tasks[n].Status == statusTask {
					result = append(result, tasks[n])
				}
			}
			if len(tasks) == 0 {
				http.Error(w, "tasks not found", http.StatusNotFound)
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(result)
			return
		}
		//id
		taksID := r.URL.Query().Get("id")
		if taksID != "" {
			id, err := strconv.Atoi(taksID)
			if err != nil {
				http.Error(w, "invalid task id", http.StatusBadRequest)
				return
			}

			task, ok := tasks[id]
			if !ok {
				http.Error(w, "task not found", http.StatusNotFound)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(task)
			return
		}

		//all
		if len(tasks) == 0 {
			http.Error(w, "tasks not found", http.StatusNotFound)
			return
		}
		for n := range tasks {
			all = append(all, tasks[n])
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(all)
	case r.Method == http.MethodPut:
		idStr := strings.TrimPrefix(r.URL.Path, "/tasks/")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			http.Error(w, "invalid id", http.StatusBadRequest)
			return
		}
		var updated Task
		if err := json.NewDecoder(r.Body).Decode(&updated); err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}
		updated.ID = id
		updated.UpdatedAt = time.Now().UTC()
		tasks[id] = updated
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(updated)
	case r.Method == http.MethodDelete:
		idStr := strings.TrimPrefix(r.URL.Path, "/tasks/")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			http.Error(w, "invalid id", http.StatusBadRequest)
			return
		}
		delete(tasks, id)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(tasks)
	default:
		http.Error(w, "Method not Allowed", http.StatusMethodNotAllowed)
	}
}
func main() {

}
