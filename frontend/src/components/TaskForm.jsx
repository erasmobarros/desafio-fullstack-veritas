import React, { useState } from 'react'

export default function TaskForm({ initialTask, onSave, onCancel }) {
  const [title, setTitle] = useState(initialTask?.title ?? '')
  const [description, setDescription] = useState(initialTask?.description ?? '')
  const [status, setStatus] = useState(initialTask?.status ?? 'todo')
  const [error, setError] = useState('')

  function handleSubmit(e) {
    e.preventDefault()

    if (!title.trim()) {
      setError('O título é obrigatório.')
      return
    }

    onSave({ title: title.trim(), description: description.trim(), status })
  }

  return (
    <div className="modal-overlay">
      <div className="modal">
        <h3>{initialTask ? 'Editar tarefa' : 'Nova tarefa'}</h3>

        <form onSubmit={handleSubmit}>
          <label>
            Título *
            <input
              type="text"
              value={title}
              onChange={(e) => setTitle(e.target.value)}
              autoFocus
            />
          </label>

          <label>
            Descrição (opcional)
            <textarea
              value={description}
              onChange={(e) => setDescription(e.target.value)}
              rows={3}
            />
          </label>

          <label>
            Status
            <select value={status} onChange={(e) => setStatus(e.target.value)}>
              <option value="todo">A Fazer</option>
              <option value="in_progress">Em Progresso</option>
              <option value="done">Concluídas</option>
            </select>
          </label>

          {error && <p className="form-error">{error}</p>}

          <div className="modal-actions">
            <button type="button" onClick={onCancel}>Cancelar</button>
            <button type="submit" className="primary">Salvar</button>
          </div>
        </form>
      </div>
    </div>
  )
}