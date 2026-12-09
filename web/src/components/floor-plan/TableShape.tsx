import type { KeyboardEvent } from 'react'
import type { Table } from '../../api/types'

/** 'pick' is a solid, high-contrast "this one is available" for pictures sent to guests. */
export type Tone = 'free' | 'busy' | 'small' | 'off' | 'neutral' | 'pick'

const fills: Record<Tone, { fill: string; stroke: string; text: string }> = {
  free: { fill: '#e2f5f2', stroke: '#0e8f80', text: '#0a5c53' },
  busy: { fill: 'url(#fp-hatch)', stroke: '#9aa3b2', text: '#5b6475' },
  small: { fill: '#fdf3dc', stroke: '#b7791f', text: '#7a4f12' },
  off: { fill: '#f3f4f6', stroke: '#d4d8df', text: '#a3aab6' },
  neutral: { fill: '#ffffff', stroke: '#5b6475', text: '#1a2233' },
  pick: { fill: '#0e8f80', stroke: '#0a5c53', text: '#ffffff' },
}

const CHAIR_W = 10
const CHAIR_D = 7
const CHAIR_GAP = 3
const MIN_HIT = 36 // SVG units; keeps small 2-seat tables tappable once zoomed

/**
 * Chairs go along the two long sides (top/bottom when the table is wider than tall,
 * left/right otherwise), split evenly — matching how the sketch draws them.
 */
function chairs(t: Table) {
  const out: { x: number; y: number; w: number; h: number }[] = []
  const perSide = [Math.ceil(t.capacity / 2), Math.floor(t.capacity / 2)]
  const horizontal = t.width >= t.height // chairs above and below
  const span = horizontal ? t.width : t.height
  perSide.forEach((n, side) => {
    for (let i = 0; i < n; i++) {
      const along = -span / 2 + (span * (i + 0.5)) / n
      const off = (horizontal ? t.height : t.width) / 2 + CHAIR_GAP + CHAIR_D / 2
      const sign = side === 0 ? -1 : 1
      out.push(
        horizontal
          ? { x: along - CHAIR_W / 2, y: sign * off - CHAIR_D / 2, w: CHAIR_W, h: CHAIR_D }
          : { x: sign * off - CHAIR_D / 2, y: along - CHAIR_W / 2, w: CHAIR_D, h: CHAIR_W },
      )
    }
  })
  return out
}

export default function TableShape({
  table: t,
  tone,
  selected = false,
  dimmed = false,
  label,
  fontSize: fontSizeOverride,
  onActivate,
}: {
  table: Table
  tone: Tone
  selected?: boolean
  dimmed?: boolean
  label: string
  fontSize?: number
  onActivate?: () => void
}) {
  const c = fills[tone]
  const interactive = !!onActivate
  const fontSize = fontSizeOverride ?? Math.max(9, Math.min(14, Math.min(t.width, t.height) * 0.5))
  const hitW = Math.max(MIN_HIT, t.width + 2 * (CHAIR_D + CHAIR_GAP))
  const hitH = Math.max(MIN_HIT, t.height + 2 * (CHAIR_D + CHAIR_GAP))

  const onKeyDown = (e: KeyboardEvent) => {
    if (e.key === 'Enter' || e.key === ' ') {
      e.preventDefault()
      onActivate?.()
    }
  }

  return (
    <g
      transform={`translate(${t.cx} ${t.cy}) rotate(${t.rotation})`}
      opacity={dimmed ? 0.35 : 1}
      className={interactive ? 'fp-table cursor-pointer outline-none' : undefined}
      role={interactive ? 'button' : 'img'}
      tabIndex={interactive ? 0 : undefined}
      aria-label={label}
      aria-pressed={interactive ? selected : undefined}
      onClick={onActivate}
      onKeyDown={interactive ? onKeyDown : undefined}
      data-table-id={t.id}
    >
      {/* invisible, generous hit target */}
      <rect x={-hitW / 2} y={-hitH / 2} width={hitW} height={hitH} fill="transparent" />
      {chairs(t).map((ch, i) => (
        <rect key={i} x={ch.x} y={ch.y} width={ch.w} height={ch.h} rx={2} fill="#fff" stroke={c.stroke} strokeWidth={1} opacity={tone === 'off' ? 0.5 : 1} />
      ))}
      {selected && (
        <rect
          x={-t.width / 2 - 5}
          y={-t.height / 2 - 5}
          width={t.width + 10}
          height={t.height + 10}
          rx={6}
          fill="none"
          stroke="#1f4fb8"
          strokeWidth={3.5}
        />
      )}
      {t.shape === 'round' ? (
        <ellipse rx={t.width / 2} ry={t.height / 2} fill={c.fill} stroke={c.stroke} strokeWidth={1.5} strokeDasharray={tone === 'off' ? '3 2' : undefined} />
      ) : (
        <rect x={-t.width / 2} y={-t.height / 2} width={t.width} height={t.height} rx={3} fill={c.fill} stroke={c.stroke} strokeWidth={1.5} strokeDasharray={tone === 'off' ? '3 2' : undefined} />
      )}
      {/* keep the number upright whatever the table's rotation */}
      <text
        transform={`rotate(${-t.rotation})`}
        textAnchor="middle"
        dominantBaseline="central"
        fontSize={fontSize}
        fontWeight={700}
        fill={selected ? '#1f4fb8' : c.text}
        style={{ userSelect: 'none' }}
      >
        {t.code}
      </text>
      {/* focus ring for keyboard users (styled via .fp-table:focus-visible in index.css) */}
      <rect className="fp-focus" x={-hitW / 2} y={-hitH / 2} width={hitW} height={hitH} rx={6} fill="none" />
    </g>
  )
}
