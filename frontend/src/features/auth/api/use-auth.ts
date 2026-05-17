'use client'
import { useMutation } from '@tanstack/react-query'
import { useRouter } from 'next/navigation'
import { apiClient } from '@/shared/lib/api'
import { useAuthStore } from '../store/auth-store'
import type { AuthResponse, LoginRequest } from '../types/auth'

export function useLogin() {
  const setAuth = useAuthStore((s) => s.setAuth)
  const router = useRouter()

  return useMutation({
    mutationFn: (req: LoginRequest) =>
      apiClient.post<AuthResponse>('/v1/auth/login', req).then((r) => r.data),
    onSuccess: (data) => {
      setAuth(data.user, data.access_token, data.refresh_token)
      if (data.user.role === 'admin') {
        router.push('/admin/categories')
      } else {
        router.push('/')
      }
    },
  })
}

export function useLogout() {
  const clearAuth = useAuthStore((s) => s.clearAuth)
  const router = useRouter()
  return () => {
    clearAuth()
    router.push('/login')
  }
}
