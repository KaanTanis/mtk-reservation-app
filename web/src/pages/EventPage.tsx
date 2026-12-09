import { ArrowLeft, LayoutGrid, List, Plus, Search, Users } from 'lucide-react'
import { useMemo, useState } from 'react'
import { Link, NavLink, useParams, useSearchParams } from 'react-router'
import { useEvent } from '../api/events'
import { useTables } from '../api/tables'
import type { EventDetail, Reservation, Status, Table } from '../api/types'
import AvailabilityShare from '../components/AvailabilityShare'
import FloorPlan, { Legend, type TableVisual } from '../components/floor-plan/FloorPlan'
import MenuButton from '../components/MenuButton'
import ReservationCard, { CardTitle } from '../components/ReservationCard'
import Sheet from '../components/Sheet'
import { Button, Placeholder, StatusBadge } from '../components/ui'
import { fullDate } from '../lib/dates'
import { isActive, nextAction } from '../lib/status'
import { tableCodes } from '../lib/tables'
import { useStatusAction } from '../lib/useStatusAction'

type Filter = 'all' | Status

/**
 * One organisation. "Liste" is who booked which table; "Salon" is the room with taken
 * tables marked. The bottom bar (Liste, +, Salon) is where a thumb reaches on a phone; on a
 * wide screen both are shown side by side, so the two tabs are hidden there and only "Yeni kayıt" stays.
 */
export default function EventPage() {
  const eventId = Number(useParams().eventId)
  const q = useEvent(eventId)
  const tables = useTables()
  const [params] = useSearchParams()
  const view = params.get('gorunum') === 'salon' ? 'salon' : 'liste'
  const highlight = Number(params.get('yeni')) || 0
  const [open, setOpen] = useState<Reservation | null>(null)

  if (q.isPending) return <Placeholder>Yükleniyor…</Placeholder>
  if (q.isError)
    return (
      <Placeholder>
        <p>{q.error.message}</p>
        <Link to="/" className="mt-4 inline-block font-semibold text-iznik">Organizasyonlara dön</Link>
      </Placeholder>
    )

  const d = q.data
  const total = (tables.data ?? []).filter((t) => t.is_active && t.is_reservable).length
  const pct = total ? Math.round((d.event.tables_taken / total) * 100) : 0

  const tab = (active: boolean) =>
    `flex min-h-14 flex-1 flex-col items-center justify-center gap-0.5 rounded-2xl text-[13px] font-semibold lg:hidden ${active ? 'text-iznik' : 'text-ink-soft hover:text-ink'}`

  return (
    <div className="min-h-full pb-[calc(5.5rem+env(safe-area-inset-bottom))] lg:pt-[4.5rem] lg:pb-0">
      <main className="mx-auto max-w-3xl lg:max-w-7xl">
        <header className="px-3 pt-[max(0.75rem,env(safe-area-inset-top))] pb-4 sm:px-5">
          <div className="flex items-center">
            <Link to="/" className="-ml-1 inline-flex min-h-12 items-center gap-2 rounded-2xl px-2 text-[15px] font-medium text-ink-soft">
              <ArrowLeft size={20} /> Organizasyonlar
            </Link>
            <span className="flex-1" />
            <MenuButton eventToken={d.event.public_token} />
          </div>
          <h1 className="mt-1 px-1 font-display text-[32px] leading-[1.05] font-semibold tracking-tight">{d.event.name}</h1>
          <p className="mt-1.5 px-1 text-[16px] text-ink-soft">{fullDate(d.event.date)}</p>
          <div className="mt-4 rounded-[28px] bg-surface p-4">
            <div className="flex items-baseline justify-between gap-3">
              <p className="text-[16px]">
                <b className="font-display text-[28px] font-semibold tabular-nums">{d.event.tables_taken}</b>
                <span className="text-ink-soft"> / {total} masa dolu</span>
              </p>
              <p className="text-right text-[15px] text-ink-soft">
                <b className="text-ink">{d.event.guests}</b> kişi
                <br />
                <b className="text-turq">{d.event.confirmed}</b> kesin, <b className="text-saffron">{d.event.bookings - d.event.confirmed}</b> opsiyon
              </p>
            </div>
            <div className="mt-3 h-2 overflow-hidden rounded-full bg-line" aria-hidden>
              <div className="h-full rounded-full bg-iznik" style={{ width: `${pct}%` }} />
            </div>
          </div>
        </header>

        <div className="lg:grid lg:grid-cols-[minmax(0,1fr)_minmax(0,1.35fr)] lg:gap-6 lg:px-5">
          <div className={view === 'liste' ? '' : 'hidden lg:block'}>
            <GuestList d={d} highlight={highlight} onOpen={setOpen} />
          </div>
          <div className={`px-3 sm:px-5 lg:px-0 ${view === 'salon' ? '' : 'hidden lg:block'}`}>
            {tables.data ? <Room d={d} tables={tables.data} onOpen={setOpen} /> : <Placeholder>Plan yükleniyor…</Placeholder>}
          </div>
        </div>
      </main>

      <nav aria-label="Organizasyon menüsü" className="fixed inset-x-0 bottom-0 z-30 border-t border-line bg-surface/95 px-3 pt-1.5 pb-[max(0.5rem,env(safe-area-inset-bottom))] backdrop-blur lg:top-0 lg:bottom-auto lg:border-t-0 lg:border-b lg:py-3">
        <div className="mx-auto flex max-w-lg items-center gap-2 lg:max-w-7xl">
          <NavLink to={`/o/${eventId}`} end className={tab(view === 'liste')}>
            <List size={24} /> Liste
          </NavLink>
          <NavLink
            to={`/o/${eventId}/yeni`}
            aria-label="Yeni kayıt"
            className="-mt-6 flex size-16 shrink-0 items-center justify-center rounded-full bg-iznik text-white shadow-[0_8px_24px_rgba(31,79,184,0.35)] active:scale-95 lg:order-last lg:mt-0 lg:ml-auto lg:h-12 lg:w-auto lg:gap-2 lg:rounded-2xl lg:px-5 lg:shadow-none"
          >
            <Plus size={30} strokeWidth={2.5} className="lg:size-5" />
            <span className="hidden font-semibold lg:inline">Yeni kayıt</span>
          </NavLink>
          <NavLink to={`/o/${eventId}?gorunum=salon`} className={tab(view === 'salon')}>
            <LayoutGrid size={24} /> Salon
          </NavLink>
        </div>
      </nav>

      <Sheet open={!!open} onClose={() => setOpen(null)} title={<CardTitle r={open ?? undefined} />}>
        {open && <ReservationCard id={open.id} event={d.event} onDone={() => setOpen(null)} />}
      </Sheet>
    </div>
  )
}

const collator = new Intl.Collator('tr', { numeric: true })
const lower = (s: string) => s.toLocaleLowerCase('tr')

function GuestList({ d, highlight, onOpen }: { d: EventDetail; highlight: number; onOpen: (r: Reservation) => void }) {
  const [query, setQuery] = useState('')
  const [filter, setFilter] = useState<Filter>('all')
  const counts = useMemo(() => {
    const c = { all: 0, option: 0, confirmed: 0, cancelled: 0 }
    for (const r of d.reservations) {
      c[r.status]++
      if (isActive(r.status)) c.all++
    }
    return c
  }, [d.reservations])

  const q = lower(query.trim())
  const digits = query.replace(/\D/g, '')
  const list = d.reservations
    .filter((r) => (filter === 'all' ? isActive(r.status) : r.status === filter))
    .filter((r) => !q || lower(r.guest_name).includes(q) || (digits.length >= 3 && r.guest_phone.replace(/\D/g, '').includes(digits)) || r.tables.some((t) => lower(t.code) === q))
    // by table number: that is how the room is run on the night
    .sort((a, b) => collator.compare(a.tables[0]?.code ?? '', b.tables[0]?.code ?? ''))

  const chip = (f: Filter, label: string) => (
    <button
      type="button"
      onClick={() => setFilter(f)}
      aria-pressed={filter === f}
      className={`min-h-11 shrink-0 rounded-full px-4 text-[15px] font-semibold ${filter === f ? 'bg-ink text-white' : 'bg-surface text-ink'}`}
    >
      {label} <span className={filter === f ? 'text-white/70' : 'text-ink-soft'}>{counts[f]}</span>
    </button>
  )

  return (
    <section>
      <div className="space-y-3 px-3 pb-3 sm:px-5 lg:px-0">
        <div className="relative">
          <Search size={20} className="pointer-events-none absolute top-1/2 left-4 -translate-y-1/2 text-ink-soft" />
          <input
            type="search"
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            placeholder="İsim, telefon ya da masa no"
            aria-label="Kayıtlarda ara"
            className="min-h-13 w-full rounded-2xl border border-line bg-surface pr-4 pl-12 text-[17px] outline-none focus:border-iznik focus:ring-3 focus:ring-iznik/15"
          />
        </div>
        <div className="-mx-3 flex gap-2 overflow-x-auto px-3 [scrollbar-width:none] sm:mx-0 sm:px-0">
          {chip('all', 'Tümü')}
          {chip('option', 'Opsiyon')}
          {chip('confirmed', 'Kesin')}
          {counts.cancelled > 0 && chip('cancelled', 'İptal')}
        </div>
      </div>

      {list.length === 0 ? (
        d.reservations.length === 0 ? (
          <div className="mx-3 rounded-[28px] border-2 border-dashed border-line px-6 py-12 text-center sm:mx-5 lg:mx-0">
            <p className="text-[17px] text-ink-soft">Henüz kayıt yok. Aşağıdaki + ile ilk misafiri ekleyin.</p>
          </div>
        ) : (
          <Placeholder>Eşleşen kayıt yok.</Placeholder>
        )
      ) : (
        <ul className="divide-y divide-line overflow-hidden bg-surface sm:mx-5 sm:rounded-[28px] lg:mx-0">
          {list.map((r) => (
            <GuestRow key={r.id} r={r} onOpen={onOpen} highlight={r.id === highlight} />
          ))}
        </ul>
      )}
    </section>
  )
}

/** Table number first (big), then who and how many, and "Kesinleştir" while it is an option. */
function GuestRow({ r, onOpen, highlight }: { r: Reservation; onOpen: (r: Reservation) => void; highlight: boolean }) {
  const { run, pending } = useStatusAction()
  const action = nextAction[r.status]
  return (
    <li id={`r-${r.id}`} className={`flex items-center gap-3 px-4 py-3.5 ${highlight ? 'anim-flash' : ''}`}>
      <button type="button" onClick={() => onOpen(r)} className={`flex min-w-0 flex-1 items-center gap-4 rounded-2xl text-left focus-visible:outline-3 focus-visible:outline-offset-4 focus-visible:outline-iznik ${isActive(r.status) ? '' : 'opacity-55'}`}>
        <span className="w-[4.25rem] shrink-0 text-center">
          <span className="block text-[12px] font-medium text-ink-soft">Masa</span>
          <span className="block font-display text-[26px] leading-none font-semibold tracking-tight">{tableCodes(r.tables)}</span>
        </span>
        <span className="min-w-0 flex-1">
          <span className="block truncate text-[17px] font-semibold">{r.guest_name}</span>
          <span className="mt-1 flex flex-wrap items-center gap-x-3 gap-y-1 text-[15px] text-ink-soft">
            <span className="inline-flex items-center gap-1"><Users size={16} aria-hidden /> {r.party_size} kişi</span>
            <StatusBadge status={r.status} />
          </span>
        </span>
      </button>
      {action && (
        <Button tone={action.tone} disabled={pending === r.id} onClick={() => run(r, action)} className="shrink-0">
          {action.label}
        </Button>
      )}
    </li>
  )
}

/** The room for this organisation: taken tables (by option/confirmed), free ones tappable. */
function Room({ d, tables, onOpen }: { d: EventDetail; tables: Table[]; onOpen: (r: Reservation) => void }) {
  const [free, setFree] = useState<Table | null>(null)
  const byId = useMemo(() => new Map(d.reservations.map((r) => [r.id, r])), [d.reservations])
  const holder = (t: Table) => byId.get(d.occupancy[String(t.id)])

  const visual = (t: Table): TableVisual => {
    if (!t.is_reservable) return { tone: 'off', label: `Masa ${t.code}, kullanılmıyor` }
    const r = holder(t)
    if (!r) return { tone: 'free', label: `Masa ${t.code}, ${t.capacity} kişilik, boş` }
    return {
      tone: r.status === 'confirmed' ? 'busy' : 'small',
      label: `Masa ${t.code}, ${r.status === 'confirmed' ? 'kesin' : 'opsiyon'}: ${r.guest_name}, ${r.party_size} kişi`,
    }
  }

  return (
    <section className="space-y-3">
      <FloorPlan
        tables={tables}
        visual={visual}
        onSelect={(t) => {
          const r = holder(t)
          if (r) onOpen(r)
          else if (t.is_reservable) setFree(t)
        }}
        className="bg-surface"
      />
      <Legend items={['free', 'small', 'busy']} labels={{ free: 'Boş', small: 'Opsiyon', busy: 'Kesin' }} />
      <AvailabilityShare d={d} tables={tables} />
      <Sheet
        open={!!free}
        onClose={() => setFree(null)}
        title={free && <h2 className="font-display text-[26px] font-semibold">Masa {free.code}<span className="ml-2 text-[17px] font-normal text-ink-soft">{free.capacity} kişilik, boş</span></h2>}
      >
        {free && (
          <Link to={`/o/${d.event.id}/yeni?masa=${free.id}`} className="mt-2 flex min-h-14 w-full items-center justify-center rounded-2xl bg-iznik text-[17px] font-semibold text-white">
            Bu masaya kayıt ekle
          </Link>
        )}
      </Sheet>
    </section>
  )
}
