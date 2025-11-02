package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	"gorm.io/gorm"
	"modernc.org/sqlite"
)

type Task struct {
	ID        uint       `gorm:"primaryKey" json:"id"`
	Task      string     `gorm:"not null" json:"task"`
	IsDone    bool       `json:"is_done"`
	DeletedAt *time.Time `gorm:"index" json:"-"`
}

var db *gorm.DB

func main() {
	var err error
	db, err = gorm.Open(sqlite.Open("tasks.db"), &gorm.Config{})
	if err != nil {
		log.Fatal("БД не стартанула:", err)
	}
	db.AutoMigrate(&Task{})

	http.HandleFunc("/tasks", tasksHandler)
	http.HandleFunc("/tasks/", taskHandler)
	fmt.Println("Сервер на http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func tasksHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		var t Task
		json.NewDecoder(r.Body).Decode(&t)
		if t.Task == "" {
			http.Error(w, "task empty", 400)
			return
		}
		db.Create(&t)
		w.WriteHeader(201)
		json.NewEncoder(w).Encode(t)
		return
	}
	if r.Method == "GET" {
		var list []Task
		db.Find(&list)
		json.NewEncoder(w).Encode(list)
		return
	}
	http.Error(w, "only POST & GET", 405)
}

func taskHandler(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Path[len("/tasks/"):]
	id, _ := strconv.Atoi(idStr)

	if r.Method == "PATCH" {
		var upd Task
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
		if db.Model(&Task{}).Where("id = ?", id).Updates(m).RowsAffected == 0 {
			http.Error(w, "not found", 404)
			return
		}
		w.WriteHeader(200)
		return
	}
	if r.Method == "DELETE" {
		db.Delete(&Task{}, id)
		w.WriteHeader(200)
		return
	}
	http.Error(w, "only PATCH & DELETE", 405)
}
