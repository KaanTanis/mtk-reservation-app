import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { api, isUnauthorized } from './client'

export type User = { id: number; name: string; email: string }
export type Me = { user: User; venue: string; timezone: string }

export const meKey = ['me'] as const

/** Current session: Me when signed in, null when not, undefined while loading. */
export function useMe() {
  return useQuery({
    queryKey: meKey,
    queryFn: async (): Promise<Me | null> => {
      try {
        return await api<Me>('/api/me')
      } catch (e) {
        if (isUnauthorized(e)) return null
        throw e
      }
    },
    refetchInterval: false,
    staleTime: 5 * 60_000,
  })
}

export function useLogin() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (body: { email: string; password: string }) =>
      api<Me>('/api/login', { method: 'POST', body }),
    onSuccess: (me) => qc.setQueryData(meKey, me),
  })
}

export function useLogout() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: () => api<void>('/api/logout', { method: 'POST' }),
    onSettled: () => {
      qc.clear()
      qc.setQueryData(meKey, null)
    },
  })
}
