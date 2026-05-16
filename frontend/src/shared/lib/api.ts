import axios from 'axios'

export const apiClient = axios.create({
  baseURL: process.env.NEXT_PUBLIC_API_URL ?? 'http://localhost:8080',
  headers: { 'Content-Type': 'application/json' },
})

apiClient.interceptors.request.use((config) => {
  const token = typeof window !== 'undefined'
    ? localStorage.getItem('access_token')
    : null
  if (token) config.headers.Authorization = `Bearer ${token}`
  return config
})

export class APIError extends Error {
  constructor(public status: number, public code: string, message: string) {
    super(message)
  }
}
