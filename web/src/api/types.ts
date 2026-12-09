// Mirrors the Go JSON shapes (internal/booking, internal/httpapi). Keep in sync.

export type Status = 'option' | 'confirmed' | 'cancelled'

export type TableRef = { id: number; code: string; capacity: number }

export type Reservation = {
  id: number
  event_id: number
  guest_name: string
  guest_phone: string
  phone_normalized: string
  party_size: number
  status: Status
  public_note: string
  internal_note: string
  capacity_override_reason: string
  tables: TableRef[]
  total_capacity: number
  created_at: string
  updated_at: string
}

export type ReservationInput = {
  guest_name: string
  guest_phone: string
  party_size: number
  table_ids: number[]
  status?: 'option' | 'confirmed' // create only
  public_note: string
  internal_note: string
  capacity_override_reason: string
}

/** An organisation (yılbaşı, düğün…): one evening, tables held for the whole event. */
export type Event = {
  id: number
  name: string
  date: string // YYYY-MM-DD
  bookings: number // active (option + confirmed)
  confirmed: number
  guests: number
  tables_taken: number
  public_token?: string // code of the customer-facing salon link; only on a single event
}

export type EventDetail = {
  event: Event
  reservations: Reservation[] // cancelled included
  occupancy: Record<string, number> // table id → reservation id holding it
}

/** Table with floor-plan geometry (SVG units, viewBox 0 0 857 542; cx/cy = centre). */
export type Table = TableRef & {
  shape: 'rect' | 'square' | 'round'
  cx: number
  cy: number
  width: number
  height: number
  rotation: number
  group_name: string
  note: string
  is_active: boolean
  is_reservable: boolean
}

export type ValidationDetails = { fields: Record<string, string> }
export type ConflictDetails = { table_ids: number[]; table_codes: string[] }
export type CapacityDetails = { capacity: number; party_size: number }
