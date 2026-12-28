# Task Management API

A RESTful API for managing tasks, built with Go (Golang).

## Technologies Used

- Go (Golang)
- RESTful APIs
- JSON
- HTTP

## Features

- Create a task
- Get all tasks
- Get a task by ID
- Update a task
- Delete a task
- Basic input validation
- Error handling

## Project Structure

```text
task-management-api/
├── main.go
├── go.mod
├── models/
│   └── task.go
├── handlers/
│   ├── task.go
│   └── task_test.go
└── routes/
    └── task.go
```

## API Endpoints

| Method | Endpoint | Description |
|---|---|---|
| GET | /tasks | Get all tasks |
| POST | /tasks | Create a task |
| GET | /tasks/{id} | Get a task by ID |
| PUT | /tasks/{id} | Update a task |
| DELETE | /tasks/{id} | Delete a task |

## How to Run

Clone the repository:

```bash
git clone https://github.com/Ahmednassar26/Task-Management-API.git
```

Navigate to the project directory:

```bash
cd Task-Management-API
```

Run the application:

```bash
go run .
```

The API runs on:

```text
http://localhost:8080
```

## Running Tests

Run the following command:

```bash
go test ./...
```

## Note

Tasks are stored in memory and will be lost when the server restarts.

## About

This is a practice project built to develop my Go backend development skills.