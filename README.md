# Task Management API

A simple RESTful API for managing tasks, built with Go (Golang).

## Technologies Used

- Go (Golang)
- RESTful APIs
- JSON
- HTTP

## Features

- Create a new task
- Get all tasks
- Get a task by ID
- Update an existing task
- Delete a task
- Basic error handling

## Project Structure

```text
task-management-api/
├── main.go
├── go.mod
├── models/
│   └── task.go
├── handlers/
│   └── task.go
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

The API will run on:

```text
http://localhost:8080
```

## Note

Tasks are currently stored in memory. Data will be lost when the server restarts.

## About

This project is part of my journey in learning Go backend development. More features will be added as the project develops.