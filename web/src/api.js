const API_BASE = import.meta.env.VITE_API_BASE || '/api/v1'
// собирает url и подставляет autorization в запрос
const TOKEN_KEY = 'tc_token'

export function getToken() {
  return localStorage.getItem(TOKEN_KEY)
}

export function setToken(t) {
  if (t) localStorage.setItem(TOKEN_KEY, t)
  else localStorage.removeItem(TOKEN_KEY)
}

function authHeader() {
  const raw = getToken()
  if (!raw) return {}
  const v = raw.trim().startsWith('Bearer ') ? raw.trim() : `Bearer ${raw.trim()}`
  return { Authorization: v }
}

export async function api(path, options = {}) {
  const headers = {
    Accept: 'application/json',
    ...authHeader(),
    ...options.headers,
  } // headers - заголовки запроса
  if (options.body && typeof options.body === 'object' && !(options.body instanceof FormData)) {
    headers['Content-Type'] = 'application/json'
    options.body = JSON.stringify(options.body)
  } // если body является объектом и не является экземпляром FormData, то устанавливаем Content-Type в application/json ожидает типичный REST APi
  const url = path.startsWith('http') ? path : `${API_BASE}${path.startsWith('/') ? path : '/' + path}` // url - url запроса
  const res = await fetch(url, { ...options, headers }) // res - ответ сервера
  const text = await res.text() // text - текст ответа сервера
  let data
  try {
    data = text ? JSON.parse(text) : null // data - данные ответа сервера
  } catch {
    data = { error: text || res.statusText } // data - кладется объект ошибки
  }
  if (!res.ok) {
    const err = new Error(data?.error || res.statusText || 'Ошибка запроса')
    err.status = res.status
    err.data = data
    throw err
  }
  return data
}
