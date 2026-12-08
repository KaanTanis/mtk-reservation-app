import { AlertTriangle, Armchair, MessageSquareText, Pencil, Phone, Users } from 'lucide-react'
import type { ReactNode } from 'react'
import { useNavigate } from 'react-router'
import { useReservation } from '../api/reservations'
import type { Event, Reservation } from '../api/types'
import { stamp } from '../lib/dates'
import { isActive, nextAction, otherActions } from '../lib/status'
import { tableCodes } from '../lib/tables'
import { useStatusAction } from '../lib/useStatusAction'
import { useVenue } from '../lib/venue'
import ShareSection from './ShareSection'
import { Button, Placeholder, StatusBadge } from './ui'

/** Everything about one booking, and everything you can do with it. */
export default function ReservationCard({ id, event, onDone }: { id: number; event: Event; onDone?: () => void }) {
  const q = useReservation(id)
  if (q.isPending) return <Placeholder>Yükleniyor…</Placeholder>
  if (q.isError) return <Placeholder>{q.error.message}</Placeholder>
  return <CardBody r={q.data} event={event} onDone={onDone} />
}

export function CardTitle({ r }: { r?: Reservation }) {
  if (!r) return null
  return (
    <div className="space-y-2">
      <h2 className="font-display text-[26px] leading-tight font-semibold">{r.guest_name}</h2>
      <StatusBadge status={r.status} />
    </div>
  )
}

function Fact({ icon, children }: { icon: ReactNode; children: ReactNode }) {
  return (
    <div className="flex min-h-12 items-center gap-3 text-[17px]">
      <span className="flex size-10 shrink-0 items-center justify-center rounded-full bg-paper text-ink-soft">{icon}</span>
      <span className="min-w-0 flex-1">{children}</span>
    </div>
  )
}

function CardBody({ r, event, onDone }: { r: Reservation; event: Event; onDone?: () => void }) {
  const venue = useVenue()
  const navigate = useNavigate()
  const { run, pending } = useStatusAction()
  const main = nextAction[r.status]
  const others = otherActions[r.status] ?? []
  const busy = pending === r.id
  const active = isActive(r.status)

  return (
    <div className="space-y-5 pt-2">
      <div className="space-y-1">
        <Fact icon={<Armchair size={20} />}>
          {active ? 'Masa' : 'Masası vardı:'} <span className="font-semibold">{tableCodes(r.tables)}</span>
          {r.tables.length > 1 && <span className="text-ink-soft"> (toplam {r.total_capacity} kişilik)</span>}
        </Fact>
        <Fact icon={<Users size={20} />}>{r.party_size} kişi</Fact>
        <Fact icon={<Phone size={20} />}>
          <span className="flex items-center gap-3">
            <span className="flex-1 tabular-nums">{r.guest_phone}</span>
            <a href={`tel:${r.phone_normalized}`} className="inline-flex min-h-11 items-center gap-2 rounded-2xl bg-iznik-wash px-4 font-semibold text-iznik">
              <Phone size={18} /> Ara
            </a>
          </span>
        </Fact>
      </div>

      {r.capacity_override_reason && (
        <div className="flex gap-3 rounded-2xl bg-saffron-wash p-4 text-[15px] text-saffron">
          <AlertTriangle size={20} className="shrink-0" />
          <span>Masalar {r.total_capacity} kişilik. Not: {r.capacity_override_reason}</span>
        </div>
      )}
      {(r.public_note || r.internal_note) && (
        <div className="space-y-3 rounded-2xl bg-paper p-4">
          {r.public_note && (
            <div>
              <p className="flex items-center gap-2 text-[14px] font-semibold text-ink-soft"><MessageSquareText size={16} /> Misafirin notu</p>
              <p className="mt-1 text-[16px] whitespace-pre-wrap">{r.public_note}</p>
            </div>
          )}
          {r.internal_note && (
            <div>
              <p className="text-[14px] font-semibold text-ink-soft">Ekip notu (misafir görmez)</p>
              <p className="mt-1 text-[16px] whitespace-pre-wrap">{r.internal_note}</p>
            </div>
          )}
        </div>
      )}

      {active && (
        <div className="space-y-2.5">
          {main && (
            <Button size="lg" tone={main.tone} className="w-full" disabled={busy} onClick={() => run(r, main)}>
              Kapora alındı, kesinleştir
            </Button>
          )}
          <div className={`grid gap-2.5 ${others.length >= 2 ? 'grid-cols-3' : 'grid-cols-2'}`}>
            <Button size="lg" onClick={() => { onDone?.(); navigate(`/kayit/${r.id}/duzenle`) }}>
              <Pencil size={18} className="shrink-0" /> Değiştir
            </Button>
            {others.map((a) => (
              <Button key={a.to} size="lg" tone={a.tone === 'danger' ? 'danger' : 'neutral'} disabled={busy} onClick={() => run(r, a)}>
                {a.label}
              </Button>
            ))}
          </div>
        </div>
      )}

      {active && <ShareSection r={r} venue={venue.name} tz={venue.timezone} eventName={event.name} eventDate={event.date} />}

      <p className="text-[14px] text-ink-soft">
        Kaydedildi: {stamp(r.created_at, venue.timezone)}
        {r.updated_at !== r.created_at && `, son değişiklik: ${stamp(r.updated_at, venue.timezone)}`}
      </p>
    </div>
  )
}
