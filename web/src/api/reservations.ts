import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { api } from './client'
import type { Reservation, ReservationInput, Status } from './types'

export function useReservation(id: number) {
  return useQuery({
    queryKey: ['reservation', id],
    queryFn: ({ signal }) => api<Reservation>(`/api/reservations/${id}`, { signal }),
    enabled: id > 0,
  })
}

function useInvalidate() {
  const qc = useQueryClient()
  return () => {
    qc.invalidateQueries({ queryKey: ['events'] })
    qc.invalidateQueries({ queryKey: ['reservation'] })
  }
}

export function useCreateReservation(eventId: number) {
  const invalidate = useInvalidate()
  return useMutation({
    mutationFn: (body: ReservationInput) => api<Reservation>(`/api/events/${eventId}/reservations`, { method: 'POST', body }),
    onSettled: invalidate,
  })
}

export function useUpdateReservation(id: number) {
  const invalidate = useInvalidate()
  return useMutation({
    mutationFn: (body: ReservationInput) => {
      const { status: _ignored, ...rest } = body // status changes only via /status
      return api<Reservation>(`/api/reservations/${id}`, { method: 'PUT', body: rest })
    },
    onSettled: invalidate,
  })
}

export function useChangeStatus() {
  const invalidate = useInvalidate()
  return useMutation({
    mutationFn: ({ id, status }: { id: number; status: Status }) =>
      api<Reservation>(`/api/reservations/${id}/status`, { method: 'POST', body: { status } }),
    onSettled: invalidate,
  })
}
