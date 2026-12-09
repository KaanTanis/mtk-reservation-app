import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { api } from './client'
import type { Status, Table } from './types'

export type ShareStatus = { active: boolean; created_at: string | null; last_accessed_at: string | null }

/** The plain link exists only in the response that created it (DB keeps a hash). */
export type CreatedShare = { url: string; created_at: string }

const key = (id: number) => ['share', id] as const

export function useShareStatus(id: number) {
  return useQuery({
    queryKey: key(id),
    queryFn: ({ signal }) => api<ShareStatus>(`/api/reservations/${id}/share`, { signal }),
  })
}

export function useCreateShare(id: number) {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: () => api<CreatedShare>(`/api/reservations/${id}/share`, { method: 'POST' }),
    onSettled: () => qc.invalidateQueries({ queryKey: key(id) }),
  })
}

export function useRevokeShare(id: number) {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: () => api<void>(`/api/reservations/${id}/share`, { method: 'DELETE' }),
    onSettled: () => qc.invalidateQueries({ queryKey: key(id) }),
  })
}

// ---- public (no session) ----

export type PublicReservation = {
  venue: string
  guest_name: string
  date: string
  time: string
  end_time: string
  party_size: number
  status: Status
  public_note: string
  tables: { code: string; capacity: number }[]
}

export type PublicTable = Pick<Table, 'code' | 'capacity' | 'shape' | 'cx' | 'cy' | 'width' | 'height' | 'rotation'>
export type PublicFloorPlan = { venue: string; tables: PublicTable[] }

/** One organisation's salon for a customer: each table taken or not, nothing about who. */
export type PublicEventPlan = {
  venue: string
  event: { name: string; date: string }
  tables: (PublicTable & { taken: boolean })[]
}

const publicOpts = { retry: false, refetchInterval: false as const, refetchOnWindowFocus: false }

export function usePublicReservation(token: string) {
  return useQuery({
    queryKey: ['public', 'r', token],
    queryFn: ({ signal }) => api<PublicReservation>(`/api/public/r/${encodeURIComponent(token)}`, { signal }),
    ...publicOpts,
  })
}

export function usePublicFloorPlan() {
  return useQuery({
    queryKey: ['public', 'floor-plan'],
    queryFn: ({ signal }) => api<PublicFloorPlan>('/api/public/floor-plan', { signal }),
    ...publicOpts,
    staleTime: 5 * 60_000,
  })
}

/** Public tables have no ids; give them stable synthetic ones so FloorPlan can render them. */
export function toPlanTables(ts: PublicTable[]): Table[] {
  return ts.map((t, i) => ({
    ...t,
    id: i + 1,
    group_name: '',
    note: '',
    is_active: true,
    is_reservable: true,
  }))
}

/** Availability changes while a customer looks, so the page refreshes itself. */
export function usePublicEvent(token: string) {
  return useQuery({
    queryKey: ['public', 'event', token],
    queryFn: ({ signal }) => api<PublicEventPlan>(`/api/public/events/${encodeURIComponent(token)}`, { signal }),
    retry: false,
    refetchInterval: 30_000,
    refetchOnWindowFocus: true,
  })
}
