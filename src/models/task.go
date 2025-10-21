package models

type Task struct {
	ID          uint
	Name        string
	Description string
	Completed   bool
}

type TaskResponse struct {
	ID          uint   `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Completed   bool   `json:"completed"`
}

type TaskRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

