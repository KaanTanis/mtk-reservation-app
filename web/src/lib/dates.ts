// Event dates are plain "YYYY-MM-DD" strings; there are no times in this app.

/** Today's date in the venue's time zone. */
export function today(tz: string, now = new Date()): string {
  return new Intl.DateTimeFormat('en-CA', { timeZone: tz }).format(now) // en-CA → YYYY-MM-DD
}

const asUTCNoon = (date: string) => new Date(`${date}T12:00:00Z`)

export function addDays(date: string, n: number): string {
  const d = asUTCNoon(date)
  d.setUTCDate(d.getUTCDate() + n)
  return d.toISOString().slice(0, 10)
}

export const isDate = (s: string | null): s is string => !!s && /^\d{4}-\d{2}-\d{2}$/.test(s)

/** "31 Aralık Perşembe" */
export function longDate(date: string): string {
  return new Intl.DateTimeFormat('tr-TR', { timeZone: 'UTC', day: 'numeric', month: 'long', weekday: 'long' }).format(asUTCNoon(date))
}

/** "31 Aralık 2026" */
export function fullDate(date: string): string {
  return new Intl.DateTimeFormat('tr-TR', { timeZone: 'UTC', day: 'numeric', month: 'long', year: 'numeric' }).format(asUTCNoon(date))
}

/** Days from `from` to `to` (both YYYY-MM-DD); negative if `to` is earlier. */
export function daysBetween(from: string, to: string): number {
  return Math.round((asUTCNoon(to).getTime() - asUTCNoon(from).getTime()) / 86_400_000)
}

/** "8 Ara 20:15" for an RFC3339 timestamp, in the venue's zone. */
export function stamp(iso: string, tz: string): string {
  return new Intl.DateTimeFormat('tr-TR', { timeZone: tz, day: 'numeric', month: 'short', hour: '2-digit', minute: '2-digit' }).format(new Date(iso))
}
