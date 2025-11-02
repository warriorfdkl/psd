package main

import (
	"crud/database"
	"crud/handlers"
	"fmt"
	"log"
	"net/http"
)

func main() {
	database.Connect()

	http.HandleFunc("/tasks", handlers.ListOrCreate)
	http.HandleFunc("/tasks/", handlers.UpdateOrDelete)
	fmt.Println("Сервер на http://localhost:8080/tasks")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
