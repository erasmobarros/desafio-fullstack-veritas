package main

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"
)

// Store guarda as tarefas em memória. O mutex garante que requisições
// concorrentes (ex: dois PUTs ao mesmo tempo) não corrompam o mapa.
type Store struct {
	mu    sync.Mutex
	tasks map[string]Task
}

func NewStore() *Store {
	return &Store{
		tasks: make(map[string]Task),
	}
}

// generateID cria um ID simples e único sem precisar de bibliotecas externas.
func generateID() string {
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	return fmt.Sprintf("%x", b)
}

// writeJSON centraliza a resposta em JSON para não repetir código em cada handler.
func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if data != nil {
		_ = json.NewEncoder(w).Encode(data)
	}
}

// writeError padroniza mensagens de erro como { "error": "..." }
func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

// ListTasks -> GET /tasks
func (s *Store) ListTasks(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()

	tasks := make([]Task, 0, len(s.tasks))
	for _, t := range s.tasks {
		tasks = append(tasks, t)
	}
	writeJSON(w, http.StatusOK, tasks)
}

// CreateTask -> POST /tasks
func (s *Store) CreateTask(w http.ResponseWriter, r *http.Request) {
	var input TaskInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "corpo da requisição inválido")
		return
	}

	if input.Title == "" {
		writeError(w, http.StatusBadRequest, "o título é obrigatório")
		return
	}
	if input.Status == "" {
		input.Status = StatusTodo // status padrão para tarefa nova
	}
	if !isValidStatus(input.Status) {
		writeError(w, http.StatusBadRequest, "status inválido (use todo, in_progress ou done)")
		return
	}

	now := time.Now()
	task := Task{
		ID:          generateID(),
		Title:       input.Title,
		Description: input.Description,
		Status:      input.Status,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	s.mu.Lock()
	s.tasks[task.ID] = task
	s.mu.Unlock()

	go s.persist() // salva em JSON em segundo plano (não trava a resposta)

	writeJSON(w, http.StatusCreated, task)
}

// UpdateTask -> PUT /tasks/{id}
func (s *Store) UpdateTask(w http.ResponseWriter, r *http.Request, id string) {
	var input TaskInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "corpo da requisição inválido")
		return
	}

	s.mu.Lock()
	task, ok := s.tasks[id]
	if !ok {
		s.mu.Unlock()
		writeError(w, http.StatusNotFound, "tarefa não encontrada")
		return
	}

	if input.Title == "" {
		s.mu.Unlock()
		writeError(w, http.StatusBadRequest, "o título é obrigatório")
		return
	}
	if !isValidStatus(input.Status) {
		s.mu.Unlock()
		writeError(w, http.StatusBadRequest, "status inválido (use todo, in_progress ou done)")
		return
	}

	task.Title = input.Title
	task.Description = input.Description
	task.Status = input.Status
	task.UpdatedAt = time.Now()
	s.tasks[id] = task
	s.mu.Unlock()

	go s.persist()

	writeJSON(w, http.StatusOK, task)
}

// DeleteTask -> DELETE /tasks/{id}
func (s *Store) DeleteTask(w http.ResponseWriter, r *http.Request, id string) {
	s.mu.Lock()
	_, ok := s.tasks[id]
	if !ok {
		s.mu.Unlock()
		writeError(w, http.StatusNotFound, "tarefa não encontrada")
		return
	}
	delete(s.tasks, id)
	s.mu.Unlock()

	go s.persist()

	writeJSON(w, http.StatusNoContent, nil)
}
