import type { Input } from '../lib/availability'
import { capacitySummary, FONT, FOOT_Y, freeTables, H, HEADER, nowStamp, PLAN_Y, STRIP, W } from '../lib/availability'
import { fullDate } from '../lib/dates'
import StaticLayer from './floor-plan/StaticLayer'
import TableShape from './floor-plan/TableShape'

/** The standalone SVG picture of free tables (see lib/availability.ts for why it looks like this). */
export default function AvailabilityPicture({ venue, d, tables, tz, now }: Input) {
  const free = freeTables(d, tables)
  const freeIds = new Set(free.map((t) => t.id))
  const summary = capacitySummary(free)
  // Keep the summary line inside the picture however many sizes there are.
  const tooLong = summary.length * 8.4 > W - 60
  const text = (extra: object) => ({ fontFamily: FONT, ...extra })

  return (
    <svg xmlns="http://www.w3.org/2000/svg" width={W} height={H} viewBox={`0 0 ${W} ${H}`} fontFamily={FONT}>
      <defs>
        <pattern id="fp-hatch" width="6" height="6" patternUnits="userSpaceOnUse" patternTransform="rotate(45)">
          <rect width="6" height="6" fill="#e3e6eb" />
          <line x1="0" y1="0" x2="0" y2="6" stroke="#b8bec9" strokeWidth="2" />
        </pattern>
      </defs>
      <rect width={W} height={H} fill="#ffffff" />

      <rect width={W} height={HEADER} fill="#1f4fb8" />
      <text x={W / 2} y={32} textAnchor="middle" fontSize={16} fill="#ffffff" fillOpacity={0.85} {...text({})}>
        {venue}
      </text>
      <text x={W / 2} y={74} textAnchor="middle" fontSize={40} fontWeight={700} fill="#ffffff" {...text({})}>
        {free.length ? 'Müsait Masalar' : 'Müsait masa kalmadı'}
      </text>
      <text x={W / 2} y={104} textAnchor="middle" fontSize={18} fill="#ffffff" {...text({})}>
        {d.event.name} · {fullDate(d.event.date)}
      </text>

      <rect y={HEADER} width={W} height={STRIP} fill="#e2f5f2" />
      <text x={W / 2} y={HEADER + STRIP / 2 + 1} textAnchor="middle" dominantBaseline="middle" fontSize={21} fontWeight={700} fill="#0a5c53" {...text({})}>
        {free.length ? 'Yeşil masalardan birini seçin, numarasını bize yazın' : 'Tüm masalar dolu'}
      </text>

      <g transform={`translate(0 ${PLAN_Y})`}>
        <StaticLayer />
        {tables
          .filter((t) => t.is_active)
          .map((t) =>
            freeIds.has(t.id) ? (
              <TableShape key={t.id} table={t} tone="pick" label={`Masa ${t.code}, müsait`} fontSize={Math.max(12, Math.min(18, Math.min(t.width, t.height) * 0.75))} />
            ) : (
              <TableShape key={t.id} table={t} tone="busy" label={`Masa ${t.code}, dolu`} />
            ),
          )}
      </g>

      <rect y={FOOT_Y} width={W} height={H - FOOT_Y} fill="#ffffff" />
      <line x1={0} y1={FOOT_Y} x2={W} y2={FOOT_Y} stroke="#e3e6eb" strokeWidth={2} />

      <g transform={`translate(32 ${FOOT_Y + 22})`}>
        <rect width={30} height={22} rx={5} fill="#0e8f80" stroke="#0a5c53" strokeWidth={1.5} />
        <text x={40} y={16} fontSize={18} fontWeight={600} fill="#1a2233" {...text({})}>
          Müsait
        </text>
        <rect x={150} width={30} height={22} rx={5} fill="url(#fp-hatch)" stroke="#9aa3b2" strokeWidth={1.5} />
        <text x={190} y={16} fontSize={18} fontWeight={600} fill="#1a2233" {...text({})}>
          Dolu
        </text>
        <text x={262} y={16} fontSize={15} fill="#5b6475" {...text({})}>
          Masanın çevresindeki sandalyeler kaç kişilik olduğunu gösterir
        </text>
      </g>

      {free.length > 0 && (
        <text
          x={32}
          y={FOOT_Y + 82}
          fontSize={17}
          fontWeight={600}
          fill="#0a5c53"
          {...(tooLong ? { textLength: W - 64, lengthAdjust: 'spacingAndGlyphs' } : {})}
          {...text({})}
        >
          {summary}
        </text>
      )}
      <text x={32} y={FOOT_Y + 116} fontSize={14} fill="#5b6475" {...text({})}>
        {nowStamp(tz, now)} itibarıyla günceldir. Durum değişebilir; seçiminizi bize yazın, onaylayalım.
      </text>
    </svg>
  )
}
