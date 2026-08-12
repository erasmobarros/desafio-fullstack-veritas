package main

import (
	"encoding/json"
	"log"
	"os"
)

const dataFile = "tasks.json"

// persist salva o estado atual das tarefas em disco.
// É chamado em goroutine (go s.persist()) para não deixar as
// requisições HTTP mais lentas esperando o disco.
func (s *Store) persist() {
	s.mu.Lock()
	tasks := make([]Task, 0, len(s.tasks))
	for _, t := range s.tasks {
		tasks = append(tasks, t)
	}
	s.mu.Unlock()

	data, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		log.Println("erro ao serializar tarefas:", err)
		return
	}

	if err := os.WriteFile(dataFile, data, 0644); err != nil {
		log.Println("erro ao salvar tasks.json:", err)
	}
}

// load lê o tasks.json (se existir) ao iniciar o servidor, para
// as tarefas sobreviverem a um restart do backend.
func (s *Store) load() {
	data, err := os.ReadFile(dataFile)
	if err != nil {
		return // arquivo ainda não existe, tudo bem, começa vazio
	}

	var tasks []Task
	if err := json.Unmarshal(data, &tasks); err != nil {
		log.Println("erro ao ler tasks.json:", err)
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	for _, t := range tasks {
		s.tasks[t.ID] = t
	}
	log.Printf("%d tarefa(s) carregada(s) de %s\n", len(tasks), dataFile)
}
