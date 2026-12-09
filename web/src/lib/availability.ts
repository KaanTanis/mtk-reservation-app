import type { EventDetail, Table } from '../api/types'
import { fullDate } from './dates'

// The picture staff send to a guest who is choosing a table. It must explain itself:
// a guest who has never seen the app should know what is free, what to do next and
// how recent it is without a single word from us. It carries no names or notes.

export const W = 857
export const HEADER = 124
export const STRIP = 48
export const PLAN_Y = HEADER + STRIP
export const PLAN_H = 542
export const FOOT_Y = PLAN_Y + PLAN_H
export const H = FOOT_Y + 134
export const FONT = 'ui-sans-serif, system-ui, -apple-system, "Segoe UI", sans-serif'

/** Tables a guest could still take: in use, bookable, and not held by any option/confirmed booking. */
export function freeTables(d: EventDetail, tables: Table[]): Table[] {
  return tables
    .filter((t) => t.is_active && t.is_reservable && !d.occupancy[String(t.id)])
    .sort((a, b) => a.code.localeCompare(b.code, 'tr', { numeric: true }))
}

/** "2 kişilik: 6 · 4 kişilik: 12" */
export function capacitySummary(free: Table[]): string {
  const counts = new Map<number, number>()
  for (const t of free) counts.set(t.capacity, (counts.get(t.capacity) ?? 0) + 1)
  return [...counts]
    .sort((a, b) => a[0] - b[0])
    .map(([cap, n]) => `${cap} kişilik: ${n}`)
    .join(' · ')
}

/** "9 Aralık 14:35", in the venue's zone. */
export function nowStamp(tz: string, now = new Date()): string {
  return new Intl.DateTimeFormat('tr-TR', { timeZone: tz, day: 'numeric', month: 'long', hour: '2-digit', minute: '2-digit' }).format(now)
}

export type Input = { venue: string; d: EventDetail; tables: Table[]; tz: string; now?: Date }

/** The message that goes with the picture (WhatsApp caption); safe to paste as is. */
export function availabilityCaption({ venue, d, tables, tz, now }: Input): string {
  const free = freeTables(d, tables)
  const head = `${venue} · ${d.event.name}, ${fullDate(d.event.date)}`
  if (free.length === 0) {
    return `${head}\n\nÜzgünüz, bu organizasyon için şu an müsait masamız kalmadı. Bekleme listesi için bize yazabilirsiniz.`
  }
  return [
    head,
    '',
    'Müsait masalarımız görselde yeşil renkle gösterilmiştir. Oturmak istediğiniz masanın numarasını ve kaç kişi geleceğinizi bize yazın, sizin için ayıralım.',
    '',
    `Müsait masalar: ${capacitySummary(free)}`,
    `Görsel ${nowStamp(tz, now)} itibarıyla günceldir; masa durumu değişirse size haber veririz.`,
  ].join('\n')
}

/** Draws the SVG on a canvas (2× for sharp text when a phone zooms in) and returns a PNG. */
export async function svgToPng(svg: string, scale = 2): Promise<Blob> {
  const img = new Image()
  img.src = 'data:image/svg+xml;charset=utf-8,' + encodeURIComponent(svg)
  await img.decode()
  const canvas = document.createElement('canvas')
  canvas.width = W * scale
  canvas.height = H * scale
  const ctx = canvas.getContext('2d')
  if (!ctx) throw new Error('Görsel üretilemedi.')
  ctx.fillStyle = '#ffffff'
  ctx.fillRect(0, 0, canvas.width, canvas.height)
  ctx.drawImage(img, 0, 0, canvas.width, canvas.height)
  return new Promise((resolve, reject) =>
    canvas.toBlob((b) => (b ? resolve(b) : reject(new Error('Görsel üretilemedi.'))), 'image/png'),
  )
}

/** The link a customer opens to see which tables are free right now. */
export const eventSalonUrl = (token: string) => `${location.origin}/salon/${token}`
