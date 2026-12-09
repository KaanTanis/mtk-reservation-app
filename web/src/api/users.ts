import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { api } from './client'

export type Account = { id: number; name: string; email: string; active: boolean; created_at: string }

const usersKey = ['users'] as const

export function useUsers() {
  return useQuery({
    queryKey: usersKey,
    queryFn: ({ signal }) => api<{ users: Account[] }>('/api/users', { signal }),
  })
}

export function useCreateUser() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (body: { name: string; email: string; password: string }) =>
      api<Account>('/api/users', { method: 'POST', body }),
    onSettled: () => qc.invalidateQueries({ queryKey: usersKey }),
  })
}

export function useSetUserActive() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (v: { id: number; active: boolean }) =>
      api<Account>(`/api/users/${v.id}/active`, { method: 'POST', body: { active: v.active } }),
    onSettled: () => qc.invalidateQueries({ queryKey: usersKey }),
  })
}

export function useResetUserPassword() {
  return useMutation({
    mutationFn: (v: { id: number; password: string }) =>
      api<void>(`/api/users/${v.id}/password`, { method: 'POST', body: { password: v.password } }),
  })
}

export function useChangeOwnPassword() {
  return useMutation({
    mutationFn: (body: { current_password: string; new_password: string }) =>
      api<void>('/api/me/password', { method: 'POST', body }),
  })
}
