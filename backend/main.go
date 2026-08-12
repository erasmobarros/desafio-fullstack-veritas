package main

import (
	"log"
	"net/http"
)

// corsMiddleware libera o acesso do frontend (que roda em outra porta,
// ex: localhost:5173) para chamar essa API. Sem isso o navegador bloqueia
// as requisições por política de CORS.
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		// O navegador manda um OPTIONS "de teste" (preflight) antes de
		// POST/PUT/DELETE. Respondemos 204 direto, sem passar pro handler real.
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func main() {
	store := NewStore()
	store.load() // tenta recuperar tarefas salvas de execuções anteriores

	mux := http.NewServeMux()

	// Rotas com método + path (recurso Go 1.22+).
	mux.HandleFunc("GET /tasks", store.ListTasks)
	mux.HandleFunc("POST /tasks", store.CreateTask)
	mux.HandleFunc("PUT /tasks/{id}", func(w http.ResponseWriter, r *http.Request) {
		store.UpdateTask(w, r, r.PathValue("id"))
	})
	mux.HandleFunc("DELETE /tasks/{id}", func(w http.ResponseWriter, r *http.Request) {
		store.DeleteTask(w, r, r.PathValue("id"))
	})

	handler := corsMiddleware(mux)

	addr := ":8080"
	log.Printf("Servidor rodando em http://localhost%s\n", addr)
	if err := http.ListenAndServe(addr, handler); err != nil {
		log.Fatal(err)
	}
}
