package main

import (
	"fmt"
	"net/http"

	"github.com/Ahmednassar26/task-management-api/routes"
)

func main() {
	routes.RegisterTaskRoutes()

	fmt.Println("Task Management API is running on port 8080")

	http.ListenAndServe(":8080", nil)
}
