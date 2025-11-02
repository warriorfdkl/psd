package handlers

import (
	"crud/database"
	"crud/models"
	"encoding/json"
	"net/http"
	"strconv"
)

func ListOrCreate(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		var t models.Task
		json.NewDecoder(r.Body).Decode(&t)
		if t.Task == "" {
			http.Error(w, "empty", 400)
			return
		}
		database.DB.Create(&t)
		w.WriteHeader(201)
		json.NewEncoder(w).Encode(t)
		return
	}

	if r.Method == http.MethodGet {
		var tasks []models.Task
		database.DB.Where("deleted_at IS NULL").Find(&tasks)
		json.NewEncoder(w).Encode(tasks)
		return
	}

	http.Error(w, "POST/GET only", 405)
}

func UpdateOrDelete(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Path[len("/tasks/"):]
	id, _ := strconv.Atoi(idStr)

	if r.Method == http.MethodPatch {
		var upd models.Task
		json.NewDecoder(r.Body).Decode(&upd)
		m := map[string]any{}
		if upd.Task != "" {
			m["task"] = upd.Task
		}
		if upd.IsDone {
			m["is_done"] = upd.IsDone
		}
		if len(m) == 0 {
			http.Error(w, "nothing", 400)
			return
		}
		database.DB.Model(&models.Task{}).Where("id = ?", id).Updates(m)
		w.WriteHeader(200)
		return
	}

	if r.Method == http.MethodDelete {
		deleted := true
		database.DB.Model(&models.Task{ID: uint(id)}).Update("deleted_at", &deleted)
		w.WriteHeader(200)
		return
	}

	http.Error(w, "PATCH/DELETE only", 405)
}
