import type { EventDetail, Table } from '../api/types'

export type TableState = 'free' | 'too_small' | 'taken' | 'closed'

/**
 * What a table means for a booking of `party` people in this event. A table held by
 * the booking being edited (`selfId`) counts as free.
 */
export function tableState(t: Table, detail: EventDetail, party: number, selfId = 0): TableState {
  if (!t.is_active || !t.is_reservable) return 'closed'
  const holder = detail.occupancy[String(t.id)]
  if (holder && holder !== selfId) return 'taken'
  return party > 0 && t.capacity < party ? 'too_small' : 'free'
}
