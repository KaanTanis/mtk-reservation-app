import { useMe } from '../api/auth'

/** Venue name and time zone from /api/me. Only call inside RequireAuth, where `me` is loaded. */
export function useVenue(): { name: string; timezone: string } {
  const me = useMe()
  if (!me.data) throw new Error('useVenue outside RequireAuth')
  return { name: me.data.venue, timezone: me.data.timezone }
}
