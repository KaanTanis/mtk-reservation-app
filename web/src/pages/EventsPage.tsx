import { useState, type FormEvent } from 'react'
import { Link, useNavigate } from 'react-router'
import { ChevronDown, Pencil, Plus } from 'lucide-react'
import { ApiError } from '../api/client'
import { useCreateEvent, useDeleteEvent, useEvents, useUpdateEvent } from '../api/events'
import type { Event, ValidationDetails } from '../api/types'
import { useFeedback } from '../components/Feedback'
import MenuButton from '../components/MenuButton'
import Sheet from '../components/Sheet'
import { Alert, Button, Field, Placeholder, inputClass } from '../components/ui'
import { daysBetween, fullDate, today } from '../lib/dates'
import { useVenue } from '../lib/venue'

function relative(date: string, now: string): string {
  const d = daysBetween(now, date)
  if (d === 0) return 'Bugün'
  if (d === 1) return 'Yarın'
  return d > 1 ? `${d} gün sonra` : ''
}

/** Create (event undefined) or edit/delete an organisation. */
function EventSheet({ event, onClose }: { event?: Event; onClose: () => void }) {
  const venue = useVenue()
  const navigate = useNavigate()
  const { toast, confirm } = useFeedback()
  const create = useCreateEvent()
  const update = useUpdateEvent(event?.id ?? 0)
  const del = useDeleteEvent(event?.id ?? 0)
  const [name, setName] = useState(event?.name ?? '')
  const [date, setDate] = useState(event?.date ?? today(venue.timezone))
  const [fields, setFields] = useState<{ name?: string; date?: string }>({})
  const [error, setError] = useState('')
  const busy = create.isPending || update.isPending || del.isPending

  function fail(e: Error) {
    if (e instanceof ApiError && e.code === 'validation') {
      setFields((e.details as ValidationDetails | undefined)?.fields ?? {})
      setError('')
    } else {
      setFields({})
      setError(e.message)
    }
  }

  function onSubmit(e: FormEvent) {
    e.preventDefault()
    setFields({})
    setError('')
    const body = { name: name.trim(), date }
    if (event) {
      update.mutate(body, {
        onSuccess: () => {
          toast('Kaydedildi')
          onClose()
        },
        onError: fail,
      })
    } else {
      create.mutate(body, {
        onSuccess: (ev) => {
          toast('Organizasyon oluşturuldu')
          onClose()
          navigate(`/o/${ev.id}`)
        },
        onError: fail,
      })
    }
  }

  async function onDelete() {
    const ok = await confirm({ title: 'Organizasyon silinsin mi?', body: 'Bu işlem geri alınamaz.', yes: 'Evet, sil', danger: true })
    if (!ok) return
    del.mutate(undefined, {
      onSuccess: () => {
        toast('Organizasyon silindi')
        onClose()
      },
      onError: (e) => toast(e.message, 'error'),
    })
  }

  return (
    <Sheet
      open
      onClose={onClose}
      title={<h2 className="font-display text-[24px] leading-tight font-semibold tracking-tight">{event ? 'Organizasyonu düzenle' : 'Yeni organizasyon'}</h2>}
    >
      <form onSubmit={onSubmit} className="mt-3 space-y-4">
        <Field label="Organizasyon adı" error={fields.name}>
          <input
            required
            autoFocus={!event}
            value={name}
            onChange={(e) => setName(e.target.value)}
            placeholder="Örn. Yılbaşı 2027"
            aria-invalid={!!fields.name}
            className={inputClass}
          />
        </Field>
        <Field label="Tarih" error={fields.date}>
          <input type="date" required value={date} onChange={(e) => setDate(e.target.value)} aria-invalid={!!fields.date} className={inputClass} />
        </Field>
        {error && <Alert>{error}</Alert>}
        <div className="grid gap-2.5 pt-1">
          <Button type="submit" tone="primary" size="lg" disabled={busy || !name.trim() || !date}>
            {event ? 'Kaydet' : 'Oluştur'}
          </Button>
          {event && (
            <Button size="lg" tone="danger" disabled={busy} onClick={onDelete}>
              Sil
            </Button>
          )}
        </div>
      </form>
    </Sheet>
  )
}

function EventRow({ event, total, now, past, onEdit }: { event: Event; total: number; now: string; past: boolean; onEdit: () => void }) {
  const hint = past ? '' : relative(event.date, now)
  const pct = total > 0 ? Math.min(100, Math.round((event.tables_taken / total) * 100)) : 0
  return (
    <li className={`relative rounded-[28px] bg-surface ${past ? 'opacity-60' : ''}`}>
      <Link to={`/o/${event.id}`} className="block min-h-12 space-y-3 rounded-[28px] p-5 pr-16 focus-visible:outline-3 focus-visible:outline-iznik">
        <div className="space-y-0.5">
          <h3 className="font-display text-[22px] leading-tight font-semibold tracking-tight break-words text-ink">{event.name}</h3>
          <p className="text-[16px] text-ink-soft">{hint ? `${fullDate(event.date)}, ${hint}` : fullDate(event.date)}</p>
        </div>
        <div className="space-y-1.5">
          <p className="text-[16px] font-medium text-ink">
            {event.tables_taken} / {total} masa dolu
          </p>
          <div className="h-2 overflow-hidden rounded-full bg-line" aria-hidden>
            <div className="h-full rounded-full bg-iznik" style={{ width: `${pct}%` }} />
          </div>
          <p className="text-[16px] text-ink-soft">
            {event.guests} kişi, {event.confirmed} kesin
          </p>
        </div>
      </Link>
      <button
        type="button"
        onClick={onEdit}
        aria-label="Düzenle"
        className="absolute top-3 right-3 flex size-12 items-center justify-center rounded-full text-ink-soft hover:bg-paper"
      >
        <Pencil size={20} />
      </button>
    </li>
  )
}

export default function EventsPage() {
  const venue = useVenue()
  const events = useEvents()
  const [sheet, setSheet] = useState<{ event?: Event } | null>(null)
  const [showPast, setShowPast] = useState(false)
  const now = today(venue.timezone)

  const list = events.data?.events ?? []
  const total = events.data?.total_tables ?? 0
  const upcoming = list.filter((e) => e.date >= now).sort((a, b) => a.date.localeCompare(b.date))
  const past = list.filter((e) => e.date < now).sort((a, b) => b.date.localeCompare(a.date))

  const createButton = (
    <Button tone="primary" size="lg" className="w-full" onClick={() => setSheet({})}>
      <Plus size={22} />
      Yeni organizasyon
    </Button>
  )

  return (
    <main className="mx-auto flex min-h-full w-full max-w-xl flex-col gap-5 bg-paper px-4 pt-[max(1rem,env(safe-area-inset-top))] pb-10">
      <header className="flex items-center justify-between gap-3">
        <div className="min-w-0">
          <p className="truncate text-[16px] text-ink-soft">{venue.name}</p>
          <h1 className="font-display text-[30px] leading-tight font-semibold tracking-tight text-ink">Organizasyonlar</h1>
        </div>
        <MenuButton />
      </header>

      {events.isPending ? (
        <Placeholder>Yükleniyor…</Placeholder>
      ) : events.isError ? (
        <Placeholder>{events.error.message}</Placeholder>
      ) : list.length === 0 ? (
        <section className="space-y-5 rounded-[28px] bg-surface p-6 text-center">
          <p className="text-[17px] text-ink-soft">
            Henüz organizasyon yok. Yılbaşı programı gibi bir organizasyon oluşturup misafir kayıtlarını toplamaya başlayın.
          </p>
          {createButton}
        </section>
      ) : (
        <>
          {createButton}
          {upcoming.length > 0 && (
            <ul className="space-y-3">
              {upcoming.map((e) => (
                <EventRow key={e.id} event={e} total={total} now={now} past={false} onEdit={() => setSheet({ event: e })} />
              ))}
            </ul>
          )}
          {past.length > 0 && (
            <section className="space-y-3">
              <button
                type="button"
                onClick={() => setShowPast((v) => !v)}
                aria-expanded={showPast}
                className="flex min-h-12 w-full items-center justify-between gap-2 rounded-2xl px-2 text-left text-[17px] font-semibold text-ink-soft hover:bg-surface"
              >
                Geçmiş organizasyonlar ({past.length})
                <ChevronDown size={20} className={`transition-transform ${showPast ? 'rotate-180' : ''}`} />
              </button>
              {showPast && (
                <ul className="space-y-3">
                  {past.map((e) => (
                    <EventRow key={e.id} event={e} total={total} now={now} past onEdit={() => setSheet({ event: e })} />
                  ))}
                </ul>
              )}
            </section>
          )}
        </>
      )}

      {sheet && <EventSheet key={sheet.event?.id ?? 'new'} event={sheet.event} onClose={() => setSheet(null)} />}
    </main>
  )
}
