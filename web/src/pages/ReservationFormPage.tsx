import { ArrowLeft, Armchair, Check, Minus, Phone, Plus, Users, X } from 'lucide-react'
import { useEffect, useMemo, useRef, useState, type ReactNode } from 'react'
import { useNavigate, useParams, useSearchParams } from 'react-router'
import { ApiError } from '../api/client'
import { useEvent } from '../api/events'
import { useCreateReservation, useReservation, useUpdateReservation } from '../api/reservations'
import { useTables } from '../api/tables'
import type { ConflictDetails, EventDetail, Reservation, ReservationInput, Table, ValidationDetails } from '../api/types'
import { useFeedback } from '../components/Feedback'
import FloorPlan, { Legend, type TableVisual } from '../components/floor-plan/FloorPlan'
import type { Tone } from '../components/floor-plan/TableShape'
import Sheet from '../components/Sheet'
import { Alert, Button, Field, inputClass, Placeholder } from '../components/ui'
import { suggestTable, tableState, type TableState } from '../lib/tableState'

/**
 * New / change booking for an organisation, as a short wizard in the order a phone
 * call goes: how many → which table → who → read back and save. Tapping a number moves
 * on by itself; the best-fitting free table is pre-selected. Changing a booking opens on
 * the summary. The server re-checks everything on save (409 / 422).
 */
export default function ReservationFormPage() {
  const params = useParams()
  const editId = Number(params.id) || 0
  const existing = useReservation(editId)
  const eventId = editId ? existing.data?.event_id ?? 0 : Number(params.eventId) || 0
  const event = useEvent(eventId)
  const tables = useTables()

  if ((editId && existing.isPending) || event.isPending || tables.isPending) return <Placeholder>Yükleniyor…</Placeholder>
  const err = existing.error ?? event.error ?? tables.error
  if (err) return <Placeholder>{err.message}</Placeholder>
  return <Wizard key={editId || 'new'} detail={event.data!} tables={tables.data!} existing={editId ? existing.data : undefined} />
}

type Step = 'kisi' | 'masa' | 'misafir' | 'ozet'
const STEPS: Step[] = ['kisi', 'masa', 'misafir', 'ozet']
type FormState = Omit<ReservationInput, 'status'> & { status: 'option' | 'confirmed' }
type SetField = <K extends keyof FormState>(k: K, v: FormState[K]) => void

const fieldStep: Record<string, Step> = {
  party_size: 'kisi',
  table_ids: 'masa',
  capacity_override_reason: 'masa',
  guest_name: 'misafir',
  guest_phone: 'misafir',
}

function Wizard({ detail, tables, existing }: { detail: EventDetail; tables: Table[]; existing?: Reservation }) {
  const navigate = useNavigate()
  const [params] = useSearchParams()
  const { toast } = useFeedback()
  const editing = !!existing
  const eventId = detail.event.id
  // Coming from the room view ("add a booking to this table"): the table is already known.
  const [fromPlan] = useState(() => !existing && Number(params.get('masa')) > 0)

  const [f, setF] = useState<FormState>(() =>
    existing
      ? {
          guest_name: existing.guest_name,
          guest_phone: existing.guest_phone,
          party_size: existing.party_size,
          table_ids: existing.tables.map((t) => t.id),
          status: 'option',
          public_note: existing.public_note,
          internal_note: existing.internal_note,
          capacity_override_reason: existing.capacity_override_reason,
        }
      : {
          guest_name: '',
          guest_phone: '',
          party_size: 2,
          table_ids: fromPlan ? [Number(params.get('masa'))] : [],
          status: 'option',
          public_note: '',
          internal_note: '',
          capacity_override_reason: '',
        },
  )
  const set: SetField = (k, v) => setF((s) => ({ ...s, [k]: v }))

  const [step, setStep] = useState<Step>(existing ? 'ozet' : 'kisi')
  const [errors, setErrors] = useState<Record<string, string>>({})
  const [notice, setNotice] = useState<ReactNode>(null)
  const go = (s: Step) => {
    setNotice(null)
    setStep(s)
    window.scrollTo({ top: 0 })
  }
  const stepIndex = STEPS.indexOf(step)
  const exit = () => navigate(`/o/${eventId}`)
  const back = () => (editing ? (step === 'ozet' ? exit() : go('ozet')) : stepIndex === 0 ? exit() : go(STEPS[stepIndex - 1]))
  const next = () => go(editing ? 'ozet' : STEPS[stepIndex + 1])

  const create = useCreateReservation(eventId)
  const update = useUpdateReservation(existing?.id ?? 0)
  const saving = create.isPending || update.isPending

  // A new party size makes the suggested table stale; a table chosen on purpose
  // (from the room view, or the saved one when editing) stays.
  const setParty = (n: number) => setF((s) => ({ ...s, party_size: n, table_ids: fromPlan || editing ? s.table_ids : [] }))

  function save() {
    setErrors({})
    setNotice(null)
    const onError = (err: Error) => {
      if (!(err instanceof ApiError)) return setNotice(err.message)
      switch (err.code) {
        case 'validation': {
          const fields = (err.details as ValidationDetails).fields
          setErrors(fields)
          setStep(STEPS.find((s) => Object.keys(fields).some((k) => fieldStep[k] === s)) ?? 'ozet')
          setNotice('Lütfen işaretli yeri düzeltin.')
          break
        }
        case 'capacity_short':
          setErrors({ capacity_override_reason: 'Kısa bir açıklama yazın.' })
          setStep('masa')
          setNotice(err.message)
          break
        case 'table_conflict': {
          const d = err.details as ConflictDetails | undefined
          setF((s) => ({ ...s, table_ids: s.table_ids.filter((t) => !d?.table_ids?.includes(t)) }))
          setStep('masa')
          setNotice(`${err.message} Lütfen başka masa seçin.`)
          break
        }
        default:
          setNotice(err.message)
      }
    }
    const onSuccess = (r: Reservation) => {
      toast(editing ? 'Değişiklik kaydedildi' : 'Kayıt eklendi')
      navigate(`/o/${eventId}?yeni=${r.id}`)
    }
    if (editing) update.mutate({ ...f }, { onSuccess, onError })
    else create.mutate({ ...f }, { onSuccess, onError })
  }

  const canNext = step === 'masa' ? f.table_ids.length > 0 : step === 'misafir' ? f.guest_name.trim() !== '' && f.guest_phone.trim() !== '' : true

  return (
    <div className="mx-auto flex min-h-dvh max-w-lg flex-col bg-paper">
      <header className="sticky top-0 z-20 bg-paper/95 px-3 pt-[max(0.5rem,env(safe-area-inset-top))] pb-3 backdrop-blur">
        <div className="flex items-center">
          <button type="button" onClick={back} aria-label="Geri" className="flex size-12 items-center justify-center rounded-full hover:bg-surface">
            <ArrowLeft size={24} />
          </button>
          <div className="min-w-0 flex-1 text-center">
            <p className="truncate text-[16px] font-semibold">{editing ? 'Kaydı değiştir' : 'Yeni kayıt'}</p>
            <p className="truncate text-[13px] text-ink-soft">{detail.event.name}</p>
          </div>
          <button type="button" onClick={exit} aria-label="Kapat" className="flex size-12 items-center justify-center rounded-full hover:bg-surface">
            <X size={24} />
          </button>
        </div>
        {!editing && (
          <div className="mt-1 flex gap-1.5 px-2" role="progressbar" aria-valuemin={1} aria-valuemax={STEPS.length} aria-valuenow={stepIndex + 1} aria-label="Adım">
            {STEPS.map((s, i) => (
              <span key={s} className={`h-1.5 flex-1 rounded-full transition-colors ${i <= stepIndex ? 'bg-iznik' : 'bg-line'}`} />
            ))}
          </div>
        )}
      </header>

      <main className="flex-1 px-4 pb-36">
        {notice && <div className="mt-2"><Alert>{notice}</Alert></div>}
        {step === 'kisi' && (
          <PartyStep
            value={f.party_size}
            onPick={(n) => {
              setParty(n)
              go(editing ? 'ozet' : fromPlan ? 'misafir' : 'masa')
            }}
            onChange={setParty}
            onNext={next}
            error={errors.party_size}
          />
        )}
        {step === 'masa' && (
          <TableStep f={f} detail={detail} tables={tables} selfId={existing?.id ?? 0} onTables={(ids) => set('table_ids', ids)} onReason={(v) => set('capacity_override_reason', v)} reasonError={errors.capacity_override_reason} tableError={errors.table_ids} />
        )}
        {step === 'misafir' && <GuestStep f={f} set={set} errors={errors} />}
        {step === 'ozet' && <SummaryStep f={f} set={set} go={go} editing={editing} errors={errors} tables={tables} />}
      </main>

      {step !== 'kisi' && (
        <div className="fixed inset-x-0 bottom-0 z-20 bg-gradient-to-t from-paper from-60% to-paper/0 px-4 pt-8 pb-[max(1rem,env(safe-area-inset-bottom))]">
          <div className="mx-auto max-w-lg">
            {step === 'ozet' ? (
              <Button size="lg" tone="primary" className="w-full" onClick={save} disabled={saving}>
                {saving ? 'Kaydediliyor…' : editing ? 'Değişikliği kaydet' : 'Kaydı ekle'}
              </Button>
            ) : (
              <Button size="lg" tone="primary" className="w-full" onClick={next} disabled={!canNext}>
                {editing ? 'Tamam' : 'Devam'}
              </Button>
            )}
          </div>
        </div>
      )}
    </div>
  )
}

function Question({ children, sub }: { children: ReactNode; sub?: ReactNode }) {
  return (
    <div className="mt-5 mb-6">
      <h1 className="font-display text-[34px] leading-[1.05] font-semibold tracking-tight">{children}</h1>
      {sub && <p className="mt-2 text-[16px] text-ink-soft">{sub}</p>}
    </div>
  )
}

const bigChoice = (on: boolean) =>
  `flex items-center justify-center rounded-3xl border-2 transition-[background-color,transform] active:scale-[0.97] ${on ? 'border-iznik bg-iznik text-white' : 'border-transparent bg-surface text-ink hover:border-line'}`

function PartyStep({ value, onPick, onChange, onNext, error }: { value: number; onPick: (n: number) => void; onChange: (n: number) => void; onNext: () => void; error?: string }) {
  const [more, setMore] = useState(value > 8)
  return (
    <>
      <Question>Kaç kişi?</Question>
      {error && <div className="mb-4"><Alert>{error}</Alert></div>}
      <div className="grid grid-cols-4 gap-2.5">
        {[1, 2, 3, 4, 5, 6, 7, 8].map((n) => (
          <button key={n} type="button" onClick={() => onPick(n)} aria-label={`${n} kişi`} aria-pressed={value === n && !more} className={`${bigChoice(value === n && !more)} aspect-square font-display text-[34px] font-semibold`}>
            {n}
          </button>
        ))}
      </div>
      {!more ? (
        <button type="button" onClick={() => { setMore(true); onChange(Math.max(9, value)) }} className="mt-3 min-h-14 w-full rounded-3xl bg-surface text-[17px] font-semibold">
          Daha kalabalık
        </button>
      ) : (
        <div className="mt-3 rounded-3xl bg-surface p-3">
          <div className="flex items-center gap-3">
            <Button size="lg" aria-label="Azalt" onClick={() => onChange(Math.max(1, value - 1))}><Minus size={22} /></Button>
            <span className="flex-1 text-center font-display text-[38px] font-semibold tabular-nums" aria-live="polite">{value}</span>
            <Button size="lg" aria-label="Arttır" onClick={() => onChange(Math.min(100, value + 1))}><Plus size={22} /></Button>
          </div>
          <Button size="lg" tone="primary" className="mt-3 w-full" onClick={onNext}>{value} kişi, devam</Button>
        </div>
      )}
    </>
  )
}

const toneOf: Record<TableState, Tone> = { free: 'free', too_small: 'small', taken: 'busy', closed: 'off' }

function TableStep({ f, detail, tables, selfId, onTables, onReason, reasonError, tableError }: { f: FormState; detail: EventDetail; tables: Table[]; selfId: number; onTables: (ids: number[]) => void; onReason: (v: string) => void; reasonError?: string; tableError?: string }) {
  const [pickerOpen, setPickerOpen] = useState(false)
  const byId = useMemo(() => new Map(tables.map((t) => [t.id, t])), [tables])
  const best = suggestTable(tables, detail, f.party_size, selfId)
  const empty = f.table_ids.length === 0

  // Pre-select the suggestion once so the common case is a single "Devam". Only once:
  // if the user clears it to pick something else, it must stay cleared.
  const autoPicked = useRef(false)
  useEffect(() => {
    if (best && empty && !autoPicked.current) onTables([best.id])
    autoPicked.current = true
  }, [best, empty, onTables])

  const chosen = f.table_ids.map((id) => byId.get(id)).filter((t): t is Table => !!t)
  const capacity = chosen.reduce((n, t) => n + t.capacity, 0)
  const short = chosen.length > 0 && capacity < f.party_size
  const taken = chosen.filter((t) => tableState(t, detail, 0, selfId) === 'taken')
  const isSuggestion = best && chosen.length === 1 && chosen[0].id === best.id

  return (
    <>
      <Question sub={`${f.party_size} kişi için`}>Hangi masa?</Question>
      {tableError && <div className="mb-4"><Alert>{tableError}</Alert></div>}

      {chosen.length > 0 ? (
        <div className="rounded-[28px] bg-surface p-5">
          <p className="text-[15px] font-medium text-ink-soft">{isSuggestion ? 'En uygun boş masa' : 'Seçtiğiniz masa'}</p>
          <p className="mt-1.5 font-display text-[44px] leading-none font-semibold tracking-tight">Masa {chosen.map((t) => t.code).join(' + ')}</p>
          <p className={`mt-3 flex items-center gap-1.5 text-[16px] font-semibold ${short ? 'text-saffron' : 'text-turq'}`}>
            {short ? `${capacity} kişilik, ${f.party_size - capacity} kişi eksik` : <><Check size={18} /> {capacity} kişilik, yeterli</>}
          </p>
        </div>
      ) : (
        <div className="rounded-[28px] bg-surface p-5 text-[16px] text-ink-soft">
          {f.party_size} kişiyi tek başına alan boş masa kalmadı. Planı açıp birkaç masayı birlikte seçebilirsiniz.
        </div>
      )}
      {taken.length > 0 && <div className="mt-3"><Alert>Masa {taken.map((t) => t.code).join(', ')} başka bir kayıtta. Başka masa seçin.</Alert></div>}

      <Button size="lg" className="mt-3 w-full" onClick={() => setPickerOpen(true)}>
        <Armchair size={20} /> {chosen.length ? 'Başka masa seç' : 'Planı aç'}
      </Button>

      {short && (
        <div className="mt-5">
          <Field label="Masa küçük kalıyor, nasıl olacak?" error={reasonError} hint="Örneğin: sandalye eklenecek">
            <input className={inputClass} value={f.capacity_override_reason} onChange={(e) => onReason(e.target.value)} aria-invalid={!!reasonError} />
          </Field>
        </div>
      )}

      <TablePickerSheet open={pickerOpen} onClose={() => setPickerOpen(false)} tables={tables} detail={detail} selfId={selfId} selected={f.table_ids} onChange={onTables} party={f.party_size} />
    </>
  )
}

function TablePickerSheet({ open, onClose, tables, detail, selfId, selected, onChange, party }: { open: boolean; onClose: () => void; tables: Table[]; detail: EventDetail; selfId: number; selected: number[]; onChange: (ids: number[]) => void; party: number }) {
  const state = (t: Table) => tableState(t, detail, party, selfId)
  const chosen = tables.filter((t) => selected.includes(t.id))
  const capacity = chosen.reduce((n, t) => n + t.capacity, 0)
  const words: Record<TableState, string> = { free: 'boş', too_small: 'boş, tek başına küçük', taken: 'dolu', closed: 'kullanılmıyor' }

  const toggle = (t: Table) => {
    const on = selected.includes(t.id)
    const s = state(t)
    if (!on && (s === 'taken' || s === 'closed')) return
    onChange(on ? selected.filter((x) => x !== t.id) : [...selected, t.id])
  }
  const visual = (t: Table): TableVisual => ({ tone: toneOf[state(t)], label: `Masa ${t.code}, ${t.capacity} kişilik, ${words[state(t)]}` })
  // Tables that seat the party alone first (best fit on top), then the small ones to combine.
  const byFit = (a: Table, b: Table) => a.capacity - b.capacity || a.code.localeCompare(b.code, 'tr', { numeric: true })
  const list = [...tables.filter((t) => state(t) === 'free').sort(byFit), ...tables.filter((t) => state(t) === 'too_small').sort(byFit)]

  return (
    <Sheet
      open={open}
      onClose={onClose}
      size="lg"
      title={<h2 className="font-display text-[24px] font-semibold">Masa seçin</h2>}
      footer={
        <div className="flex items-center gap-3">
          <p className="min-w-0 flex-1 text-[15px] text-ink-soft">
            {chosen.length ? <>Masa <b className="text-ink">{chosen.map((t) => t.code).join(', ')}</b>, {capacity} kişilik ({party} kişi)</> : 'Birden fazla masa seçebilirsiniz.'}
          </p>
          <Button size="lg" tone="primary" onClick={onClose}>Tamam</Button>
        </div>
      }
    >
      <p className="mb-3 text-[15px] text-ink-soft">Boş masaya dokunun. Yakınlaştırmak için iki parmakla açın.</p>
      <FloorPlan tables={tables} visual={visual} selected={selected} onSelect={toggle} className="bg-surface" />
      <div className="mt-3"><Legend items={['free', 'small', 'busy']} labels={{ busy: 'Dolu' }} /></div>
      <p className="mt-6 mb-2 text-[16px] font-semibold">Ya da listeden seçin</p>
      <div className="grid grid-cols-4 gap-2">
        {list.map((t) => {
          const on = selected.includes(t.id)
          return (
            <button key={t.id} type="button" aria-pressed={on} aria-label={`Listeden masa ${t.code}, ${t.capacity} kişilik`} onClick={() => toggle(t)} className={`flex min-h-16 flex-col items-center justify-center rounded-2xl border-2 ${on ? 'border-iznik bg-iznik text-white' : 'border-line bg-surface'}`}>
              <span className="font-display text-[20px] font-semibold">{t.code}</span>
              <span className={`text-[13px] ${on ? 'text-white/85' : 'text-ink-soft'}`}>{t.capacity} kişilik</span>
            </button>
          )
        })}
      </div>
    </Sheet>
  )
}

function GuestStep({ f, set, errors }: { f: FormState; set: SetField; errors: Record<string, string> }) {
  return (
    <>
      <Question>Kimin adına?</Question>
      <div className="space-y-5">
        <Field label="Ad soyad" error={errors.guest_name}>
          <input autoComplete="off" autoFocus className={inputClass} value={f.guest_name} onChange={(e) => set('guest_name', e.target.value)} aria-invalid={!!errors.guest_name} />
        </Field>
        <Field label="Telefon" error={errors.guest_phone}>
          <div className="relative">
            <Phone size={20} className="pointer-events-none absolute top-1/2 left-4 -translate-y-1/2 text-ink-soft" />
            <input type="tel" inputMode="tel" autoComplete="off" placeholder="0532 123 45 67" className={`${inputClass} pl-12 tabular-nums`} value={f.guest_phone} onChange={(e) => set('guest_phone', e.target.value)} aria-invalid={!!errors.guest_phone} />
          </div>
        </Field>
      </div>
    </>
  )
}

function SummaryRow({ icon, onEdit, children }: { icon: ReactNode; onEdit: () => void; children: ReactNode }) {
  return (
    <button type="button" onClick={onEdit} className="flex min-h-16 w-full items-center gap-3.5 px-4 py-2.5 text-left text-[17px] hover:bg-paper">
      <span className="text-ink-soft">{icon}</span>
      <span className="min-w-0 flex-1">{children}</span>
      <span className="text-[15px] font-semibold text-iznik">Değiştir</span>
    </button>
  )
}

function SummaryStep({ f, set, go, editing, errors, tables }: { f: FormState; set: SetField; go: (s: Step) => void; editing: boolean; errors: Record<string, string>; tables: Table[] }) {
  const codes = f.table_ids.map((id) => tables.find((t) => t.id === id)?.code ?? '…').join(', ')
  const [notesOpen, setNotesOpen] = useState(!!(f.public_note || f.internal_note || errors.public_note || errors.internal_note))

  return (
    <>
      <Question sub={editing ? 'Değiştirmek istediğiniz satıra dokunun.' : 'Her şey doğruysa kaydedin.'}>{f.guest_name || 'Misafir'}</Question>
      <div className="divide-y divide-line overflow-hidden rounded-[28px] bg-surface">
        <SummaryRow icon={<Users size={22} />} onEdit={() => go('kisi')}>{f.party_size} kişi</SummaryRow>
        <SummaryRow icon={<Armchair size={22} />} onEdit={() => go('masa')}>
          Masa <b>{codes}</b>
          {f.capacity_override_reason && <span className="block text-[15px] text-saffron">{f.capacity_override_reason}</span>}
        </SummaryRow>
        <SummaryRow icon={<Phone size={22} />} onEdit={() => go('misafir')}>
          <span className="tabular-nums">{f.guest_phone}</span>
        </SummaryRow>
      </div>

      <div className="mt-4 space-y-4 rounded-[28px] bg-surface p-4">
        {!editing && (
          <label className="flex min-h-12 cursor-pointer items-start gap-3 pt-1 text-[16px]">
            <input type="checkbox" className="mt-0.5 size-6 shrink-0 accent-turq" checked={f.status === 'confirmed'} onChange={(e) => set('status', e.target.checked ? 'confirmed' : 'option')} />
            <span>
              Kapora alındı, kesin kayıt
              <span className="block text-[14px] text-ink-soft">İşaretlemezseniz “Opsiyon” olarak kaydedilir; masa yine ayrılır.</span>
            </span>
          </label>
        )}
        {!notesOpen ? (
          <button type="button" onClick={() => setNotesOpen(true)} className="flex min-h-12 items-center gap-2 text-[16px] font-semibold text-iznik">
            <Plus size={20} /> Not ekle
          </button>
        ) : (
          <>
            <Field label="Misafirin notu" hint="Misafire gönderilen linkte de görünür. Örn: doğum günü, mama sandalyesi." error={errors.public_note}>
              <textarea rows={2} className={inputClass} value={f.public_note} onChange={(e) => set('public_note', e.target.value)} />
            </Field>
            <Field label="Ekip notu" hint="Yalnız ekip görür." error={errors.internal_note}>
              <textarea rows={2} className={inputClass} value={f.internal_note} onChange={(e) => set('internal_note', e.target.value)} />
            </Field>
          </>
        )}
      </div>
    </>
  )
}

