import axios from 'axios'

const hostname = typeof window !== 'undefined' ? window.location.hostname : 'localhost'
const baseURL = import.meta.env.VITE_API_URL ||
  (hostname === 'localhost' || hostname === '127.0.0.1'
    ? 'http://localhost:8080'
    : `http://${hostname}:8080`)

const api = axios.create({
  baseURL,
})

api.interceptors.request.use((config) => {
  const token = localStorage.getItem('token')
  if (token) config.headers.Authorization = `Bearer ${token}`
  return config
})

export default api
