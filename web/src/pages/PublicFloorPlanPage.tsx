import { useMemo } from 'react'
import { toPlanTables, usePublicFloorPlan } from '../api/share'
import FloorPlan from '../components/floor-plan/FloorPlan'
import PublicLayout from '../components/PublicLayout'
import { Alert } from '../components/ui'

/** /salon — general layout with table numbers and capacities. No names, no occupancy. */
export default function PublicFloorPlanPage() {
  const plan = usePublicFloorPlan()
  const tables = useMemo(() => (plan.data ? toPlanTables(plan.data.tables) : []), [plan.data])
  const counts = useMemo(() => {
    const m = new Map<number, number>()
    for (const t of tables) m.set(t.capacity, (m.get(t.capacity) ?? 0) + 1)
    return [...m.entries()].sort((a, b) => a[0] - b[0])
  }, [tables])

  return (
    <PublicLayout title={plan.data ? `${plan.data.venue} · Salon planı` : 'Salon planı'}>
      <header className="space-y-1">
        <p className="text-[16px] text-ink-soft">{plan.data?.venue}</p>
        <h1 className="font-display text-[32px] leading-tight font-semibold tracking-tight">Salon planı</h1>
      </header>
      {plan.isError && <Alert>{plan.error.message}</Alert>}
      {plan.isPending && <p className="text-[16px] text-ink-soft">Yükleniyor…</p>}
      {tables.length > 0 && (
        <>
          <FloorPlan tables={tables} visual={(t) => ({ tone: 'neutral', label: `Masa ${t.code}, ${t.capacity} kişilik` })} />
          <p className="rounded-[28px] bg-surface p-5 text-[16px] text-ink-soft">
            {counts.map(([cap, n]) => `${n} × ${cap} kişilik`).join(', ')}, toplam {tables.length} masa
          </p>
        </>
      )}
    </PublicLayout>
  )
}
