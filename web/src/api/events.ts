import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { api } from './client'
import type { Event, EventDetail } from './types'

export function useEvents() {
  return useQuery({
    queryKey: ['events'],
    queryFn: ({ signal }) => api<{ events: Event[]; total_tables: number }>('/api/events', { signal }),
  })
}

/** One event with all its bookings and which table each holds. Polls so several staff stay in sync. */
export function useEvent(id: number) {
  return useQuery({
    queryKey: ['events', id],
    queryFn: ({ signal }) => api<EventDetail>(`/api/events/${id}`, { signal }),
    enabled: id > 0,
  })
}

export type EventInput = { name: string; date: string }

export function useCreateEvent() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (body: EventInput) => api<Event>('/api/events', { method: 'POST', body }),
    onSettled: () => qc.invalidateQueries({ queryKey: ['events'] }),
  })
}

export function useUpdateEvent(id: number) {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (body: EventInput) => api<void>(`/api/events/${id}`, { method: 'PUT', body }),
    onSettled: () => qc.invalidateQueries({ queryKey: ['events'] }),
  })
}

export function useDeleteEvent(id: number) {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: () => api<void>(`/api/events/${id}`, { method: 'DELETE' }),
    onSettled: () => qc.invalidateQueries({ queryKey: ['events'] }),
  })
}
