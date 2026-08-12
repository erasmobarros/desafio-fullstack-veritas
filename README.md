# Mini Kanban de Tarefas — Desafio Fullstack Veritas

Aplicação fullstack de Kanban com 3 colunas fixas (A Fazer, Em Progresso, Concluídas), desenvolvida para o desafio técnico da Veritas Consultoria Empresarial.

**Stack:** React (Vite) no frontend + Go (net/http, biblioteca padrão) no backend.

## Como rodar o projeto

### Pré-requisitos
- [Go](https://go.dev/dl/) 1.22 ou superior
- [Node.js](https://nodejs.org/) 18 ou superior

### Backend

```bash
cd backend
go run .
```

O servidor sobe em `http://localhost:8080`. As tarefas são salvas automaticamente em `backend/tasks.json` a cada alteração, então elas sobrevivem a um reinício do servidor.

### Frontend

Em outro terminal:

```bash
cd frontend
npm install
npm run dev
```

A aplicação abre em `http://localhost:5173`. O backend precisa estar rodando para o frontend funcionar.

## Decisões técnicas

- **Sem framework HTTP no backend**: usei apenas a biblioteca padrão do Go (`net/http`), aproveitando o roteamento por método + path introduzido no Go 1.22 (`mux.HandleFunc("GET /tasks", ...)`). Isso evita dependências externas e deixa o `go.mod` enxuto.
- **Armazenamento em memória + persistência em JSON**: as tarefas ficam em um `map[string]Task` protegido por `sync.Mutex` (evita condições de corrida entre requisições concorrentes). A cada criação/edição/exclusão, o estado é salvo em `tasks.json` em uma goroutine separada, para não deixar a resposta HTTP mais lenta esperando o disco.
- **Movimentação entre colunas via botões (← →)**, em vez de drag-and-drop: prioridade foi entregar o CRUD completo e bem testado dentro do MVP. Drag-and-drop está listado como bônus e é uma melhoria futura natural.
- **Atualização otimista no frontend**: ao mover uma tarefa, a interface atualiza imediatamente e só reverte se a API retornar erro, deixando a experiência mais fluida.
- **CORS liberado com `Access-Control-Allow-Origin: *`**: simplifica o desenvolvimento local. Em produção, o ideal seria restringir para o domínio real do frontend.

## Limitações conhecidas

- Sem autenticação/usuários — qualquer pessoa com acesso à API pode ler e modificar todas as tarefas.
- Sem testes automatizados (unitários ou de integração).
- Sem Docker — o projeto roda diretamente com `go run` e `npm run dev`.
- Reordenação de tarefas dentro da mesma coluna não é suportada (só troca de coluna).
- IDs gerados via `crypto/rand` são simples (6 bytes em hexadecimal) — suficientes para o escopo do desafio, mas não seguem um padrão como UUID.

## Melhorias futuras

- Drag-and-drop para mover tarefas (bônus do edital).
- Testes automatizados no backend (`go test`) e no frontend.
- Dockerizar backend e frontend para facilitar a execução.
- Autenticação simples e separação de tarefas por usuário/quadro.

## Estrutura do projeto

```
/backend
  main.go       - rotas HTTP e middleware de CORS
  handlers.go   - lógica de CRUD (list, create, update, delete)
  models.go     - struct Task e validação de status
  persist.go    - persistência em tasks.json
/frontend
  src/
    api.js               - camada de comunicação com a API
    App.jsx               - estado global e orquestração do CRUD
    components/
      Column.jsx           - coluna do Kanban
      TaskCard.jsx          - cartão de tarefa individual
      TaskForm.jsx          - modal de criação/edição
/docs
  user-flow.png  - diagrama do fluxo do usuário
```
