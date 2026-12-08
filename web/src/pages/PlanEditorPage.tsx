import { useEffect, useMemo, useRef, useState, type KeyboardEvent, type PointerEvent } from 'react'
import { ArrowLeft } from 'lucide-react'
import { Link, useBlocker } from 'react-router'
import { ApiError } from '../api/client'
import { useSaveLayout, useTables, type TableDraft } from '../api/tables'
import type { Table, ValidationDetails } from '../api/types'
import StaticLayer from '../components/floor-plan/StaticLayer'
import TableShape from '../components/floor-plan/TableShape'
import { Alert, Button, Field, inputClass } from '../components/ui'

const VB = { w: 857, h: 542 }
const clamp = (v: number, lo: number, hi: number) => Math.min(hi, Math.max(lo, v))
const round = (v: number) => Math.round(v)
const normRot = (r: number) => {
  let x = ((((r + 180) % 360) + 360) % 360) - 180
  if (x === -180) x = 180
  return x
}

/**
 * Floor-plan editor. Tables live in a local draft until "Kaydet", which sends only the
 * changed/new ones to PUT /api/tables/layout in one transaction. The original sketch can
 * be shown behind the plan to line tables up with reality.
 */
export default function PlanEditorPage() {
  const tables = useTables()
  if (tables.isPending) return <p className="p-6 text-[16px] text-ink-soft">Yükleniyor…</p>
  if (tables.isError) return <div className="p-4"><Alert>{tables.error.message}</Alert></div>
  return <Editor initial={tables.data} />
}

function Editor({ initial }: { initial: Table[] }) {
  const [draft, setDraft] = useState<TableDraft[]>(initial)
  const [dirty, setDirty] = useState<Set<number>>(new Set())
  const [selectedId, setSelectedId] = useState<number | null>(null)
  const [refOpacity, setRefOpacity] = useState(0.35)
  const [errors, setErrors] = useState<Record<number, Record<string, string>>>({})
  const [formError, setFormError] = useState('')
  const [savedAt, setSavedAt] = useState<string | null>(null)
  const nextTempId = useRef(-1)
  const save = useSaveLayout()

  const selected = draft.find((t) => t.id === selectedId) ?? null
  const isDirty = dirty.size > 0

  // Warn before leaving with unsaved changes (in-app navigation and tab close).
  const blocker = useBlocker(isDirty)
  useEffect(() => {
    if (blocker.state === 'blocked') {
      if (window.confirm('Kaydedilmemiş değişiklikler var. Çıkılsın mı?')) blocker.proceed()
      else blocker.reset()
    }
  }, [blocker])
  useEffect(() => {
    if (!isDirty) return
    const h = (e: BeforeUnloadEvent) => e.preventDefault()
    window.addEventListener('beforeunload', h)
    return () => window.removeEventListener('beforeunload', h)
  }, [isDirty])

  function patch(id: number, p: Partial<TableDraft>) {
    setDraft((ts) => ts.map((t) => (t.id === id ? { ...t, ...p } : t)))
    setDirty((d) => new Set(d).add(id))
    setSavedAt(null)
  }

  function addTable() {
    const id = nextTempId.current--
    const used = new Set(draft.map((t) => t.code))
    let n = draft.length + 1
    while (used.has(String(n))) n++
    const t: TableDraft = {
      id,
      code: String(n),
      capacity: 4,
      shape: 'rect',
      cx: 430,
      cy: 250,
      width: 40,
      height: 30,
      rotation: 0,
      group_name: '',
      note: '',
      is_active: true,
      is_reservable: true,
    }
    setDraft((ts) => [...ts, t])
    setDirty((d) => new Set(d).add(id))
    setSelectedId(id)
  }

  function onSave() {
    const changed = draft.filter((t) => dirty.has(t.id))
    setErrors({})
    setFormError('')
    save.mutate(changed, {
      onSuccess: (fresh) => {
        setDraft(fresh)
        setDirty(new Set())
        setSavedAt(new Date().toLocaleTimeString('tr-TR', { hour: '2-digit', minute: '2-digit' }))
        // a new table got a real id: keep it selected by code
        if (selected && selected.id <= 0) setSelectedId(fresh.find((t) => t.code === selected.code)?.id ?? null)
      },
      onError: (err) => {
        if (err instanceof ApiError && err.code === 'validation') {
          // keys look like "tables.<index in request>.<field>"
          const byTable: Record<number, Record<string, string>> = {}
          for (const [key, msg] of Object.entries((err.details as ValidationDetails).fields)) {
            const [, idx, field] = key.split('.')
            const t = changed[Number(idx)]
            if (t) (byTable[t.id] ??= {})[field] = msg
          }
          setErrors(byTable)
          const first = Object.keys(byTable)[0]
          if (first) setSelectedId(Number(first))
          setFormError(`${Object.keys(byTable).length} masada hata var; işaretli alanları düzeltin.`)
        } else {
          setFormError(err.message)
        }
      },
    })
  }

  function discard() {
    if (!window.confirm('Tüm kaydedilmemiş değişiklikler geri alınsın mı?')) return
    setDraft(initial)
    setDirty(new Set())
    setErrors({})
    setFormError('')
    setSelectedId(null)
  }

  return (
    <main className="mx-auto max-w-7xl space-y-4 bg-paper px-4 pt-[max(1rem,env(safe-area-inset-top))] pb-8">
      <Link to="/" className="inline-flex min-h-12 items-center gap-2 text-[16px] font-semibold text-iznik">
        <ArrowLeft size={20} aria-hidden />
        Güne dön
      </Link>
      <div className="flex flex-wrap items-center gap-2">
        <h1 className="mr-auto font-display text-[28px] leading-tight font-semibold tracking-tight">Masaların yerini düzenle</h1>
        {savedAt && !isDirty && <span className="text-[15px] font-medium text-turq">Kaydedildi ({savedAt})</span>}
        {isDirty && <span className="text-[15px] font-medium text-saffron">{dirty.size} masada kaydedilmemiş değişiklik</span>}
        <Button onClick={addTable}>+ Masa ekle</Button>
        <Button onClick={discard} disabled={!isDirty || save.isPending}>
          Geri al
        </Button>
        <Button tone="primary" onClick={onSave} disabled={!isDirty || save.isPending}>
          {save.isPending ? 'Kaydediliyor…' : 'Kaydet'}
        </Button>
      </div>
      {formError && <Alert>{formError}</Alert>}
      <p className="text-[15px] text-ink-soft sm:hidden">Düzenleme için tablet ya da bilgisayar önerilir.</p>

      <div className="grid gap-4 lg:grid-cols-[minmax(0,1fr)_20rem]">
        <div className="space-y-2">
          <Canvas
            draft={draft}
            selectedId={selectedId}
            refOpacity={refOpacity}
            errorIds={new Set(Object.keys(errors).map(Number))}
            onSelect={setSelectedId}
            onMove={(id, cx, cy) => patch(id, { cx, cy })}
            onRotate={(id, delta) => {
              const t = draft.find((x) => x.id === id)
              if (t) patch(id, { rotation: normRot(t.rotation + delta) })
            }}
          />
          <div className="flex flex-wrap items-center gap-x-4 gap-y-1 text-[15px] text-ink-soft">
            <label className="flex items-center gap-2">
              Kroki
              <input type="range" min={0} max={0.8} step={0.05} value={refOpacity} onChange={(e) => setRefOpacity(Number(e.target.value))} className="accent-iznik" aria-label="Kroki saydamlığı" />
            </label>
            <span>Sürükle: taşı</span>
            <span>Ok tuşları: 1 birim (Shift: 10)</span>
            <span>R / Shift+R: ±15° döndür</span>
          </div>
        </div>

        {selected ? (
          <Panel key={selected.id} t={selected} errors={errors[selected.id] ?? {}} onChange={(p) => patch(selected.id, p)} onClose={() => setSelectedId(null)} />
        ) : (
          <aside className="rounded-[28px] bg-surface p-6 text-[16px] text-ink-soft">
            Düzenlemek için plandan bir masa seçin. Masalar silinmez; kullanılmayanları <b>pasif</b> yapın (geçmiş rezervasyonlar korunur).
          </aside>
        )}
      </div>
    </main>
  )
}

function Canvas({
  draft,
  selectedId,
  refOpacity,
  errorIds,
  onSelect,
  onMove,
  onRotate,
}: {
  draft: TableDraft[]
  selectedId: number | null
  refOpacity: number
  errorIds: Set<number>
  onSelect: (id: number | null) => void
  onMove: (id: number, cx: number, cy: number) => void
  onRotate: (id: number, delta: number) => void
}) {
  const svg = useRef<SVGSVGElement>(null)
  const drag = useRef<{ id: number; dx: number; dy: number } | null>(null)

  const toSvg = (e: { clientX: number; clientY: number }) => {
    const el = svg.current!
    const p = el.createSVGPoint()
    p.x = e.clientX
    p.y = e.clientY
    return p.matrixTransform(el.getScreenCTM()!.inverse())
  }

  function down(e: PointerEvent, t: TableDraft) {
    e.preventDefault()
    onSelect(t.id)
    const p = toSvg(e)
    drag.current = { id: t.id, dx: p.x - t.cx, dy: p.y - t.cy } // keep the grab offset
    svg.current!.setPointerCapture(e.pointerId)
    svg.current!.focus()
  }
  function move(e: PointerEvent) {
    const d = drag.current
    if (!d) return
    const p = toSvg(e)
    onMove(d.id, round(clamp(p.x - d.dx, 0, VB.w)), round(clamp(p.y - d.dy, 0, VB.h)))
  }
  function up() {
    drag.current = null
  }

  function key(e: KeyboardEvent) {
    const t = draft.find((x) => x.id === selectedId)
    if (!t) return
    const step = e.shiftKey ? 10 : 1
    const moves: Record<string, [number, number]> = {
      ArrowLeft: [-step, 0],
      ArrowRight: [step, 0],
      ArrowUp: [0, -step],
      ArrowDown: [0, step],
    }
    if (moves[e.key]) {
      e.preventDefault()
      const [dx, dy] = moves[e.key]
      onMove(t.id, clamp(t.cx + dx, 0, VB.w), clamp(t.cy + dy, 0, VB.h))
    } else if (e.key === 'r' || e.key === 'R') {
      e.preventDefault()
      onRotate(t.id, e.shiftKey ? -15 : 15)
    } else if (e.key === 'Escape') {
      onSelect(null)
    }
  }

  // Selected table drawn last so it sits on top while dragging.
  const ordered = useMemo(
    () => [...draft].sort((a, b) => Number(a.id === selectedId) - Number(b.id === selectedId)),
    [draft, selectedId],
  )

  return (
    <svg
      ref={svg}
      viewBox={`0 0 ${VB.w} ${VB.h}`}
      className="block h-auto w-full touch-none rounded-[28px] bg-paper outline-none select-none focus-visible:ring-3 focus-visible:ring-iznik/40"
      tabIndex={0}
      aria-label="Salon planı düzenleyici. Bir masa seçip ok tuşlarıyla taşıyın."
      onPointerMove={move}
      onPointerUp={up}
      onPointerCancel={up}
      onKeyDown={key}
      onPointerDown={(e) => {
        if (e.target === svg.current) onSelect(null)
      }}
    >
      <defs>
        <pattern id="fp-hatch" width="6" height="6" patternUnits="userSpaceOnUse" patternTransform="rotate(45)">
          <rect width="6" height="6" fill="#e3e6eb" />
          <line x1="0" y1="0" x2="0" y2="6" stroke="#b8bec9" strokeWidth="2" />
        </pattern>
      </defs>
      <StaticLayer />
      {refOpacity > 0 && (
        <image href="/salon-kroki.jpg" x={0} y={0} width={VB.w} height={VB.h} opacity={refOpacity} pointerEvents="none" />
      )}
      {ordered.map((t) => (
        <g key={t.id} onPointerDown={(e) => down(e, t)} className="cursor-move">
          <TableShape
            table={t as Table}
            tone={errorIds.has(t.id) ? 'small' : t.is_active ? (t.is_reservable ? 'neutral' : 'busy') : 'off'}
            selected={t.id === selectedId}
            label={`Masa ${t.code}, ${t.capacity} kişilik${t.is_active ? '' : ', pasif'}`}
          />
        </g>
      ))}
    </svg>
  )
}

function Panel({
  t,
  errors,
  onChange,
  onClose,
}: {
  t: TableDraft
  errors: Record<string, string>
  onChange: (p: Partial<TableDraft>) => void
  onClose: () => void
}) {
  const num = (v: string, fallback: number) => (v.trim() === '' || Number.isNaN(Number(v)) ? fallback : Number(v))
  return (
    <aside className="space-y-4 rounded-[28px] bg-surface p-6">
      <div className="flex items-center">
        <h2 className="font-display text-[22px] font-semibold tracking-tight">{t.id > 0 ? `Masa ${t.code}` : 'Yeni masa'}</h2>
        <button type="button" onClick={onClose} className="ml-auto flex size-11 items-center justify-center rounded-full text-ink-soft hover:bg-ink/5" aria-label="Paneli kapat">
          ✕
        </button>
      </div>
      <div className="grid grid-cols-2 gap-3">
        <Field label="Kod" error={errors.code}>
          <input className={inputClass} value={t.code} maxLength={10} onChange={(e) => onChange({ code: e.target.value })} aria-invalid={!!errors.code} />
        </Field>
        <Field label="Kapasite" error={errors.capacity}>
          <input type="number" min={1} max={30} className={inputClass} value={t.capacity} onChange={(e) => onChange({ capacity: num(e.target.value, t.capacity) })} aria-invalid={!!errors.capacity} />
        </Field>
        <Field label="Şekil" error={errors.shape}>
          <select className={inputClass} value={t.shape} onChange={(e) => onChange({ shape: e.target.value as TableDraft['shape'] })}>
            <option value="rect">Dikdörtgen</option>
            <option value="square">Kare</option>
            <option value="round">Yuvarlak</option>
          </select>
        </Field>
        <Field label="Döndürme (°)" error={errors.rotation} className="col-span-2">
          <div className="flex gap-1">
            <Button size="sm" aria-label="15 derece sola" onClick={() => onChange({ rotation: normRot(t.rotation - 15) })}>
              ⟲
            </Button>
            <input type="number" className={`${inputClass} text-center`} value={t.rotation} onChange={(e) => onChange({ rotation: normRot(num(e.target.value, t.rotation)) })} />
            <Button size="sm" aria-label="15 derece sağa" onClick={() => onChange({ rotation: normRot(t.rotation + 15) })}>
              ⟳
            </Button>
          </div>
        </Field>
        <Field label="Genişlik" error={errors.width}>
          <input type="number" min={8} max={200} className={inputClass} value={t.width} onChange={(e) => onChange({ width: num(e.target.value, t.width) })} aria-invalid={!!errors.width} />
        </Field>
        <Field label="Yükseklik" error={errors.height}>
          <input type="number" min={8} max={200} className={inputClass} value={t.height} onChange={(e) => onChange({ height: num(e.target.value, t.height) })} aria-invalid={!!errors.height} />
        </Field>
        <Field label="X" error={errors.cx}>
          <input type="number" className={inputClass} value={t.cx} onChange={(e) => onChange({ cx: num(e.target.value, t.cx) })} />
        </Field>
        <Field label="Y" error={errors.cy}>
          <input type="number" className={inputClass} value={t.cy} onChange={(e) => onChange({ cy: num(e.target.value, t.cy) })} />
        </Field>
      </div>
      <Field label="Grup" error={errors.group_name} hint="Örn. pencere, teras">
        <input className={inputClass} value={t.group_name} onChange={(e) => onChange({ group_name: e.target.value })} />
      </Field>
      <Field label="Not" error={errors.note}>
        <input className={inputClass} value={t.note} onChange={(e) => onChange({ note: e.target.value })} />
      </Field>
      <label className="flex min-h-12 items-center gap-3 text-[17px]">
        <input type="checkbox" className="size-6 accent-iznik" checked={t.is_reservable} onChange={(e) => onChange({ is_reservable: e.target.checked })} />
        Rezervasyona açık
      </label>
      <label className="flex min-h-12 items-center gap-3 text-[17px]">
        <input type="checkbox" className="size-6 accent-iznik" checked={t.is_active} onChange={(e) => onChange({ is_active: e.target.checked })} />
        Aktif <span className="text-[15px] text-ink-soft">(pasif masa planda görünmez)</span>
      </label>
      {errors.id && <Alert>{errors.id}</Alert>}
    </aside>
  )
}
