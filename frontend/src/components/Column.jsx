import React from 'react'
import TaskCard from './TaskCard.jsx'

export default function Column({ title, tasks, onEdit, onDelete, onMove }) {
  return (
    <div className="column">
      <div className="column-header">
        <span>{title}</span>
        <span className="column-count">{tasks.length}</span>
      </div>

      <div className="column-body">
        {tasks.length === 0 && <p className="column-empty">Nenhuma tarefa aqui</p>}

        {tasks.map((task) => (
          <TaskCard
            key={task.id}
            task={task}
            onEdit={onEdit}
            onDelete={onDelete}
            onMove={onMove}
          />
        ))}
      </div>
    </div>
  )
}