import { Armchair, CalendarDays, Users } from 'lucide-react'
import { useMemo, type ReactNode } from 'react'
import { useParams } from 'react-router'
import { ApiError } from '../api/client'
import { toPlanTables, usePublicFloorPlan, usePublicReservation } from '../api/share'
import type { Status } from '../api/types'
import FloorPlan from '../components/floor-plan/FloorPlan'
import PublicLayout from '../components/PublicLayout'
import { Placeholder } from '../components/ui'
import { longDate } from '../lib/dates'

type PublicRes = {
  venue: string
  event: string
  date: string
  guest_name: string
  party_size: number
  status: Status
  public_note: string
  tables: { code: string; capacity: number }[]
}

/** Customer-facing wording. */
const guestStatus: Record<Status, [string, string]> = {
  option: ['Ön kayıt', 'bg-saffron-wash text-saffron'],
  confirmed: ['Kesinleşti', 'bg-turq-wash text-turq'],
  cancelled: ['İptal edildi', 'bg-pomegranate-wash text-pomegranate'],
}

function Fact({ icon, children }: { icon: ReactNode; children: ReactNode }) {
  return (
    <div className="flex min-h-12 items-center gap-3 text-[17px]">
      <span className="flex size-10 shrink-0 items-center justify-center rounded-full bg-paper text-ink-soft">{icon}</span>
      <span className="min-w-0">{children}</span>
    </div>
  )
}

/** /r/:token — one reservation, minimum personal data, its table(s) highlighted on the plan. */
export default function PublicReservationPage() {
  const { token = '' } = useParams()
  const res = usePublicReservation(token)
  const plan = usePublicFloorPlan()
  const tables = useMemo(() => (plan.data ? toPlanTables(plan.data.tables) : []), [plan.data])

  if (res.isPending) return <PublicLayout title="Rezervasyon"><Placeholder>Yükleniyor…</Placeholder></PublicLayout>
  if (res.isError) {
    const gone = res.error instanceof ApiError && res.error.status === 404
    return (
      <PublicLayout title="Rezervasyon">
        <div className="space-y-2 rounded-[28px] bg-surface p-6 text-center">
          <h1 className="font-display text-[26px] leading-tight font-semibold tracking-tight">{gone ? 'Link geçersiz' : 'Bir sorun oluştu'}</h1>
          <p className="text-[17px] text-ink-soft">
            {gone ? 'Bu link geçersiz ya da süresi dolmuş. Lütfen restoranla iletişime geçin.' : res.error.message}
          </p>
        </div>
      </PublicLayout>
    )
  }

  const r = res.data as unknown as PublicRes
  const mine = new Set(r.tables.map((t) => t.code))
  const [label, cls] = guestStatus[r.status]
  const cancelled = r.status === 'cancelled'

  return (
    <PublicLayout title={`${r.venue}, Rezervasyon`}>
      <header className="space-y-1">
        <p className="text-[16px] text-ink-soft">{r.venue}</p>
        <h1 className="font-display text-[32px] leading-tight font-semibold tracking-tight">Rezervasyonunuz</h1>
        <p className="font-display text-[26px] leading-tight font-semibold tracking-tight text-iznik-deep">{r.event}</p>
      </header>

      <section className={`space-y-4 rounded-[28px] bg-surface p-6 ${cancelled ? 'opacity-70' : ''}`}>
        <div className="space-y-2">
          <h2 className="font-display text-[26px] leading-tight font-semibold tracking-tight">{r.guest_name}</h2>
          <span className={`inline-flex rounded-full px-3 py-1 text-[14px] font-semibold ${cls}`}>{label}</span>
        </div>
        <div className="space-y-1">
          <Fact icon={<CalendarDays size={20} />}>{longDate(r.date)}</Fact>
          <Fact icon={<Users size={20} />}>{r.party_size} kişi</Fact>
          <Fact icon={<Armchair size={20} />}>Masa {r.tables.map((t) => t.code).join(', ')}</Fact>
        </div>
        {r.public_note && <p className="rounded-2xl bg-paper px-4 py-3 text-[16px] whitespace-pre-wrap text-ink">{r.public_note}</p>}
      </section>

      {!cancelled && tables.length > 0 && (
        <section className="space-y-3">
          <h2 className="font-display text-[22px] leading-tight font-semibold tracking-tight">Salondaki yeriniz</h2>
          <FloorPlan
            tables={tables}
            selected={tables.filter((t) => mine.has(t.code)).map((t) => t.id)}
            visual={(t) =>
              mine.has(t.code)
                ? { tone: 'free', label: `Masa ${t.code}, sizin masanız` }
                : { tone: 'neutral', label: `Masa ${t.code}`, dimmed: true }
            }
          />
        </section>
      )}
    </PublicLayout>
  )
}
