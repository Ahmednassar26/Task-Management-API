package main

import (
	"log"
	"net/http"

	"github.com/Ahmednassar26/task-management-api/routes"
)

func main() {
	routes.RegisterTaskRoutes()

	log.Println("Task Management API is running on port 8080")

	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		log.Fatal("Server failed to start: ", err)
	}
}
