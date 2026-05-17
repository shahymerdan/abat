export interface User {
  id: string
  email: string
  full_name: string
  role: 'customer' | 'admin'
  created_at: string
}

export interface AuthResponse {
  access_token: string
  refresh_token: string
  user: User
}

export interface LoginRequest {
  email: string
  password: string
}
