import React, { useEffect, useState } from 'react'
import Column from './components/Column.jsx'
import TaskForm from './components/TaskForm.jsx'
import { getTasks, createTask, updateTask, deleteTask } from './api.js'

const COLUMNS = [
  { status: 'todo', title: 'A Fazer' },
  { status: 'in_progress', title: 'Em Progresso' },
  { status: 'done', title: 'Concluídas' },
]

export default function App() {
  const [tasks, setTasks] = useState([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [editingTask, setEditingTask] = useState(null)

  useEffect(() => {
    loadTasks()
  }, [])

  async function loadTasks() {
    setLoading(true)
    setError('')
    try {
      const data = await getTasks()
      setTasks(data ?? [])
    } catch (err) {
      setError('Não foi possível carregar as tarefas. O backend está rodando?')
    } finally {
      setLoading(false)
    }
  }

  async function handleSave(taskData) {
    setError('')
    try {
      if (editingTask?.id) {
        const updated = await updateTask(editingTask.id, taskData)
        setTasks((prev) => prev.map((t) => (t.id === updated.id ? updated : t)))
      } else {
        const created = await createTask(taskData)
        setTasks((prev) => [...prev, created])
      }
      setEditingTask(null)
    } catch (err) {
      setError(err.message || 'Erro ao salvar a tarefa.')
    }
  }

  async function handleDelete(id) {
    if (!confirm('Tem certeza que deseja excluir essa tarefa?')) return
    setError('')
    try {
      await deleteTask(id)
      setTasks((prev) => prev.filter((t) => t.id !== id))
    } catch (err) {
      setError(err.message || 'Erro ao excluir a tarefa.')
    }
  }

  async function handleMove(task, newStatus) {
    setError('')
    const previousTasks = tasks
    setTasks((prev) =>
      prev.map((t) => (t.id === task.id ? { ...t, status: newStatus } : t))
    )
    try {
      await updateTask(task.id, { ...task, status: newStatus })
    } catch (err) {
      setError(err.message || 'Erro ao mover a tarefa.')
      setTasks(previousTasks)
    }
  }

  return (
    <div className="app">
      <header className="app-header">
        <h1>Mini Kanban</h1>
        <button className="primary" onClick={() => setEditingTask({})}>
          + Nova tarefa
        </button>
      </header>

      {error && <div className="error-banner">{error}</div>}

      {loading ? (
        <p className="loading">Carregando tarefas...</p>
      ) : (
        <div className="board">
          {COLUMNS.map((col) => (
            <Column
              key={col.status}
              title={col.title}
              tasks={tasks.filter((t) => t.status === col.status)}
              onEdit={setEditingTask}
              onDelete={handleDelete}
              onMove={handleMove}
            />
          ))}
        </div>
      )}

      {editingTask && (
        <TaskForm
          initialTask={editingTask.id ? editingTask : null}
          onSave={handleSave}
          onCancel={() => setEditingTask(null)}
        />
      )}
    </div>
  )
}