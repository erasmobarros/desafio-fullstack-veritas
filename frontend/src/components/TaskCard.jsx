import React from 'react'

const STATUS_ORDER = ['todo', 'in_progress', 'done']

export default function TaskCard({ task, onEdit, onDelete, onMove }) {
  const currentIndex = STATUS_ORDER.indexOf(task.status)
  const canMoveLeft = currentIndex > 0
  const canMoveRight = currentIndex < STATUS_ORDER.length - 1

  return (
    <div className="task-card">
      <div className="task-card-header">
        <h4>{task.title}</h4>
        <div className="task-card-actions">
          <button title="Editar" onClick={() => onEdit(task)}>✏️</button>
          <button title="Excluir" onClick={() => onDelete(task.id)}>🗑️</button>
        </div>
      </div>

      {task.description && <p className="task-card-desc">{task.description}</p>}

      <div className="task-card-move">
        <button
          disabled={!canMoveLeft}
          title="Mover para coluna anterior"
          onClick={() => onMove(task, STATUS_ORDER[currentIndex - 1])}
        >
          ←
        </button>
        <button
          disabled={!canMoveRight}
          title="Mover para próxima coluna"
          onClick={() => onMove(task, STATUS_ORDER[currentIndex + 1])}
        >
          →
        </button>
      </div>
    </div>
  )
}