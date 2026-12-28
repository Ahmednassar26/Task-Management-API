package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Ahmednassar26/task-management-api/models"
)

func resetTasks() {
	tasks = []models.Task{}
	nextID = 1
}

func TestCreateTask(t *testing.T) {
	resetTasks()

	body := []byte(`{"title":"Learn Go","description":"Build API","completed":false}`)
	req := httptest.NewRequest(http.MethodPost, "/tasks", bytes.NewBuffer(body))
	rec := httptest.NewRecorder()

	CreateTask(rec, req)

	if rec.Code != http.StatusCreated {
		t.Errorf("Expected 201, got %d", rec.Code)
	}

	var task models.Task
	json.NewDecoder(rec.Body).Decode(&task)

	if task.ID != 1 || task.Title != "Learn Go" {
		t.Errorf("Unexpected task: %+v", task)
	}
}

func TestGetTasks(t *testing.T) {
	resetTasks()
	tasks = append(tasks, models.Task{ID: 1, Title: "Learn Go"})

	req := httptest.NewRequest(http.MethodGet, "/tasks", nil)
	rec := httptest.NewRecorder()

	GetTasks(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("Expected 200, got %d", rec.Code)
	}

	var result []models.Task
	json.NewDecoder(rec.Body).Decode(&result)

	if len(result) != 1 {
		t.Errorf("Expected 1 task, got %d", len(result))
	}
}

func TestGetTaskByID(t *testing.T) {
	resetTasks()
	tasks = append(tasks, models.Task{ID: 1, Title: "Learn Go"})

	req := httptest.NewRequest(http.MethodGet, "/tasks/1", nil)
	rec := httptest.NewRecorder()

	GetTaskByID(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("Expected 200, got %d", rec.Code)
	}
}

func TestUpdateTask(t *testing.T) {
	resetTasks()
	tasks = append(tasks, models.Task{ID: 1, Title: "Old Title"})

	body := []byte(`{"title":"New Title","description":"Updated","completed":true}`)
	req := httptest.NewRequest(http.MethodPut, "/tasks/1", bytes.NewBuffer(body))
	rec := httptest.NewRecorder()

	UpdateTask(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("Expected 200, got %d", rec.Code)
	}

	if tasks[0].Title != "New Title" {
		t.Errorf("Task was not updated")
	}
}

func TestDeleteTask(t *testing.T) {
	resetTasks()
	tasks = append(tasks, models.Task{ID: 1, Title: "Learn Go"})

	req := httptest.NewRequest(http.MethodDelete, "/tasks/1", nil)
	rec := httptest.NewRecorder()

	DeleteTask(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Errorf("Expected 204, got %d", rec.Code)
	}

	if len(tasks) != 0 {
		t.Errorf("Task was not deleted")
	}
}
