package main

import (
	"fmt"
	"net/http"
)

func main() {
	fmt.Println("Task Management API is running...")

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Welcome to Task Management API!")
	})

	http.ListenAndServe(":8080", nil)
}