const BASE_URL = 'http://localhost:8080'

async function handleResponse(res) {
  if (!res.ok) {
    let message = `Erro ${res.status}`
    try {
      const data = await res.json()
      if (data.error) message = data.error
    } catch {
      // resposta sem corpo JSON, mantém a mensagem genérica
    }
    throw new Error(message)
  }
  if (res.status === 204) return null
  return res.json()
}

export async function getTasks() {
  const res = await fetch(`${BASE_URL}/tasks`)
  return handleResponse(res)
}

export async function createTask(task) {
  const res = await fetch(`${BASE_URL}/tasks`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(task),
  })
  return handleResponse(res)
}

export async function updateTask(id, task) {
  const res = await fetch(`${BASE_URL}/tasks/${id}`, {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(task),
  })
  return handleResponse(res)
}

export async function deleteTask(id) {
  const res = await fetch(`${BASE_URL}/tasks/${id}`, {
    method: 'DELETE',
  })
  return handleResponse(res)
}