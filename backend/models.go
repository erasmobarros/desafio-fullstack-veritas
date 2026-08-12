package main

import "time"

// Status válidos para uma tarefa. Usamos strings simples para bater
// exatamente com as 3 colunas fixas pedidas no desafio.
const (
	StatusTodo       = "todo"
	StatusInProgress = "in_progress"
	StatusDone       = "done"
)

// isValidStatus checa se o status enviado pelo frontend é um dos 3 permitidos.
func isValidStatus(status string) bool {
	switch status {
	case StatusTodo, StatusInProgress, StatusDone:
		return true
	default:
		return false
	}
}

// Task representa uma tarefa do Kanban.
// As tags `json:"..."` controlam como o Go serializa/deserializa o JSON
// que trafega entre frontend e backend.
type Task struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description,omitempty"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

// TaskInput representa o corpo esperado em requisições POST/PUT.
// Separamos do Task porque o cliente não deve poder mandar ID, CreatedAt etc.
type TaskInput struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Status      string `json:"status"`
}
