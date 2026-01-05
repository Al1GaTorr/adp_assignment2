package model

type Task struct {
	ID      string `json:"id"`
	Payload string `json:"payload"`
	Status  string `json:"status"`
}

type Stats struct {
	Submitted  int `json:"submitted"`
	Completed  int `json:"completed"`
	InProgress int `json:"in_progress"` // Required key
}
