import { useMemo } from 'react'
import { useParams } from 'react-router'
import { toPlanTables, usePublicEvent } from '../api/share'
import FloorPlan, { Legend } from '../components/floor-plan/FloorPlan'
import PublicLayout from '../components/PublicLayout'
import { Alert } from '../components/ui'
import { fullDate } from '../lib/dates'

/**
 * /salon/:token — what a customer sees from the link staff send them: the room with the
 * free tables in green and the taken ones greyed, and what to do next, so nobody has to
 * explain it. Table numbers and capacities only; never who holds a table.
 */
export default function PublicEventPlanPage() {
  const token = useParams().token ?? ''
  const plan = usePublicEvent(token)
  const tables = useMemo(() => (plan.data ? toPlanTables(plan.data.tables) : []), [plan.data])
  const taken = useMemo(() => new Set(plan.data?.tables.filter((t) => t.taken).map((t) => t.code)), [plan.data])
  const free = useMemo(() => tables.filter((t) => !taken.has(t.code)), [tables, taken])
  const sizes = useMemo(() => {
    const m = new Map<number, number>()
    for (const t of free) m.set(t.capacity, (m.get(t.capacity) ?? 0) + 1)
    return [...m.entries()].sort((a, b) => a[0] - b[0])
  }, [free])
  const updated = plan.dataUpdatedAt
    ? new Intl.DateTimeFormat('tr-TR', { hour: '2-digit', minute: '2-digit' }).format(plan.dataUpdatedAt)
    : ''

  return (
    <PublicLayout title={plan.data ? `${plan.data.venue} · Müsait masalar` : 'Müsait masalar'}>
      <header className="space-y-1">
        <p className="text-[16px] text-ink-soft">{plan.data?.venue}</p>
        <h1 className="font-display text-[32px] leading-tight font-semibold tracking-tight">
          {plan.data && free.length === 0 ? 'Müsait masa kalmadı' : 'Müsait masalar'}
        </h1>
        {plan.data && (
          <p className="text-[17px] text-ink-soft">
            {plan.data.event.name} · {fullDate(plan.data.event.date)}
          </p>
        )}
      </header>

      {plan.isError && <Alert>{plan.error.message}</Alert>}
      {plan.isPending && <p className="text-[16px] text-ink-soft">Yükleniyor…</p>}

      {plan.data && (
        <>
          {free.length > 0 && (
            <p className="rounded-2xl bg-turq-wash px-4 py-3 text-[17px] font-semibold text-turq">
              Yeşil masalardan birini seçin, numarasını bize yazın.
            </p>
          )}
          <FloorPlan
            tables={tables}
            visual={(t) =>
              taken.has(t.code)
                ? { tone: 'busy', label: `Masa ${t.code}, dolu` }
                : { tone: 'pick', label: `Masa ${t.code}, ${t.capacity} kişilik, müsait` }
            }
          />
          <Legend items={['pick', 'busy']} />
          <section className="space-y-1.5 rounded-[28px] bg-surface p-5 text-[16px] text-ink-soft">
            {sizes.length > 0 && (
              <p className="font-semibold text-ink">{sizes.map(([cap, n]) => `${cap} kişilik: ${n}`).join(' · ')}</p>
            )}
            <p>Masanın çevresindeki sandalyeler kaç kişilik olduğunu gösterir. Planı iki parmakla yakınlaştırabilirsiniz.</p>
            <p>
              {updated && `${updated} itibarıyla güncel. `}Sayfa kendiliğinden yenilenir; masa durumu değişebilir, seçiminizi bize yazın, onaylayalım.
            </p>
          </section>
        </>
      )}
    </PublicLayout>
  )
}
