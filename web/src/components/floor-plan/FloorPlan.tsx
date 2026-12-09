import { useRef, type ReactNode } from 'react'
import { TransformComponent, TransformWrapper, useControls } from 'react-zoom-pan-pinch'
import type { Table } from '../../api/types'
import StaticLayer from './StaticLayer'
import TableShape, { type Tone } from './TableShape'

const VIEWBOX = { w: 857, h: 542 }

export type TableVisual = { tone: Tone; label: string; dimmed?: boolean }

/**
 * The floor plan: fixed architecture + DB-driven tables, with pinch/zoom/pan.
 * Callers decide what each table means right now via `visual` (availability,
 * occupancy, …) — colour encodes availability for the chosen time, not reservation status.
 */
export default function FloorPlan({
  tables,
  visual,
  selected = [],
  onSelect,
  overlay,
  className = '',
}: {
  tables: Table[]
  visual: (t: Table) => TableVisual
  selected?: number[]
  onSelect?: (t: Table) => void
  overlay?: ReactNode
  className?: string
}) {
  // A pan/pinch that ends over a table must not count as a tap on it.
  const down = useRef<{ x: number; y: number } | null>(null)
  const moved = (e: React.MouseEvent) =>
    !!down.current && Math.hypot(e.clientX - down.current.x, e.clientY - down.current.y) > 8

  return (
    <div
      className={`relative overflow-hidden rounded-[28px] border border-line bg-paper ${className}`}
      // Capture phase runs before the table's onClick: drop clicks that were really pans.
      onClickCapture={(e) => {
        if (moved(e)) e.stopPropagation()
        down.current = null
      }}
    >
      <TransformWrapper minScale={1} maxScale={5} doubleClick={{ mode: 'zoomIn', step: 0.8 }} wheel={{ step: 0.15 }} centerOnInit>
        <Controls />
        <TransformComponent wrapperStyle={{ width: '100%', height: '100%' }} contentStyle={{ width: '100%' }}>
          <svg
            viewBox={`0 0 ${VIEWBOX.w} ${VIEWBOX.h}`}
            className="block h-auto w-full touch-none select-none"
            role="group"
            aria-label="Salon planı"
            onPointerDown={(e) => (down.current = { x: e.clientX, y: e.clientY })}
          >
            <defs>
              <pattern id="fp-hatch" width="6" height="6" patternUnits="userSpaceOnUse" patternTransform="rotate(45)">
                <rect width="6" height="6" fill="#e3e6eb" />
                <line x1="0" y1="0" x2="0" y2="6" stroke="#b8bec9" strokeWidth="2" />
              </pattern>
            </defs>
            <StaticLayer />
            {tables
              .filter((t) => t.is_active)
              .map((t) => {
                const v = visual(t)
                return (
                  <TableShape
                    key={t.id}
                    table={t}
                    tone={v.tone}
                    dimmed={v.dimmed}
                    label={v.label}
                    selected={selected.includes(t.id)}
                    onActivate={onSelect ? () => onSelect(t) : undefined}
                  />
                )
              })}
          </svg>
        </TransformComponent>
      </TransformWrapper>
      {overlay}
    </div>
  )
}

function Controls() {
  const { zoomIn, zoomOut, resetTransform } = useControls()
  const btn =
    'flex size-11 items-center justify-center rounded-2xl border border-line bg-surface/95 text-lg font-semibold text-ink shadow-sm hover:bg-paper'
  return (
    <div className="absolute right-2 bottom-2 z-10 flex gap-1.5">
      <button type="button" className={btn} aria-label="Yakınlaştır" onClick={() => zoomIn()}>
        +
      </button>
      <button type="button" className={btn} aria-label="Uzaklaştır" onClick={() => zoomOut()}>
        −
      </button>
      <button type="button" className={`${btn} text-xs`} aria-label="Plana sığdır" onClick={() => resetTransform()}>
        Sığdır
      </button>
    </div>
  )
}

/** Colour key; shown under plans that use availability colours. */
export function Legend({ items, labels = {} }: { items: Tone[]; labels?: Partial<Record<Tone, string>> }) {
  const meta: Record<Tone, [string, string]> = {
    free: ['bg-turq-wash border-turq', 'Boş'],
    busy: ['border-ink-soft/40 bg-[repeating-linear-gradient(45deg,#e3e6eb_0_3px,#b8bec9_3px_5px)]', 'Dolu'],
    small: ['bg-saffron-wash border-saffron', 'Tek başına küçük'],
    off: ['bg-paper border-dashed border-line', 'Kullanılmıyor'],
    neutral: ['bg-surface border-ink-soft', 'Masa'],
    pick: ['bg-turq border-turq', 'Müsait'],
  }
  return (
    <ul className="flex flex-wrap justify-center gap-x-5 gap-y-1 text-[14px] text-ink-soft">
      {items.map((t) => (
        <li key={t} className="flex items-center gap-2">
          <span className={`inline-block size-4 rounded-[5px] border-2 ${meta[t][0]}`} />
          {labels[t] ?? meta[t][1]}
        </li>
      ))}
    </ul>
  )
}
