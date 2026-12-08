import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { api } from './client'
import type { Table } from './types'

/** Table geometry rarely changes (only in the plan editor), so no polling. */
export function useTables() {
  return useQuery({
    queryKey: ['tables'],
    queryFn: ({ signal }) => api<{ tables: Table[] }>('/api/tables', { signal }).then((r) => r.tables),
    staleTime: 5 * 60_000,
    refetchInterval: false,
  })
}

export type TableDraft = Omit<Table, 'id'> & { id: number } // id <= 0 → new table

/** Saves edited/new tables in one transaction; returns the full table list. */
export function useSaveLayout() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (tables: TableDraft[]) =>
      api<{ tables: Table[] }>('/api/tables/layout', { method: 'PUT', body: { tables } }).then((r) => r.tables),
    onSuccess: (tables) => {
      qc.setQueryData(['tables'], tables)
      qc.invalidateQueries({ queryKey: ['availability'] })
      qc.invalidateQueries({ queryKey: ['reservations'] })
    },
  })
}
