import { createContext, useCallback, useContext, useRef, useState, type ReactNode } from 'react'
import { CheckCircle2, AlertCircle } from 'lucide-react'
import Sheet from './Sheet'
import { Button } from './ui'

// Toasts ("Kaydedildi") and confirm sheets ("İptal edilsin mi?") for the whole app,
// replacing the browser's alert/confirm boxes, which look alarming to non-technical staff.

type Toast = { id: number; text: string; tone: 'ok' | 'error' }
type ConfirmOpts = { title: string; body?: string; yes: string; danger?: boolean }

type Ctx = {
  toast: (text: string, tone?: Toast['tone']) => void
  confirm: (opts: ConfirmOpts) => Promise<boolean>
}

const FeedbackContext = createContext<Ctx | null>(null)

export function FeedbackProvider({ children }: { children: ReactNode }) {
  const [toasts, setToasts] = useState<Toast[]>([])
  const [pending, setPending] = useState<(ConfirmOpts & { resolve: (v: boolean) => void }) | null>(null)
  const nextId = useRef(1)

  const toast = useCallback((text: string, tone: Toast['tone'] = 'ok') => {
    const id = nextId.current++
    setToasts((t) => [...t.slice(-2), { id, text, tone }])
    setTimeout(() => setToasts((t) => t.filter((x) => x.id !== id)), tone === 'error' ? 6000 : 3200)
  }, [])

  const confirm = useCallback(
    (opts: ConfirmOpts) => new Promise<boolean>((resolve) => setPending({ ...opts, resolve })),
    [],
  )
  const answer = (v: boolean) => {
    pending?.resolve(v)
    setPending(null)
  }

  return (
    <FeedbackContext.Provider value={{ toast, confirm }}>
      {children}
      <Sheet
        open={!!pending}
        onClose={() => answer(false)}
        title={<h2 className="font-display text-[22px] leading-tight font-semibold">{pending?.title}</h2>}
      >
        {pending?.body && <p className="mt-1 text-[16px] text-ink-soft">{pending.body}</p>}
        <div className="mt-5 grid gap-2.5">
          <Button size="lg" tone={pending?.danger ? 'danger' : 'primary'} className={pending?.danger ? '!bg-pomegranate !text-white !border-pomegranate' : ''} onClick={() => answer(true)}>
            {pending?.yes}
          </Button>
          <Button size="lg" tone="ghost" onClick={() => answer(false)}>
            Vazgeç
          </Button>
        </div>
      </Sheet>
      <div className="pointer-events-none fixed inset-x-0 bottom-[calc(6rem+env(safe-area-inset-bottom))] z-[60] flex flex-col items-center gap-2 px-4" aria-live="polite">
        {toasts.map((t) => (
          <div
            key={t.id}
            className={`anim-toast flex max-w-md items-center gap-2.5 rounded-2xl px-4 py-3 text-[15px] font-medium text-white shadow-lg ${t.tone === 'ok' ? 'bg-ink' : 'bg-pomegranate'}`}
          >
            {t.tone === 'ok' ? <CheckCircle2 size={20} className="shrink-0 text-turq-wash" /> : <AlertCircle size={20} className="shrink-0" />}
            {t.text}
          </div>
        ))}
      </div>
    </FeedbackContext.Provider>
  )
}

// eslint-disable-next-line react-refresh/only-export-components
export function useFeedback() {
  const ctx = useContext(FeedbackContext)
  if (!ctx) throw new Error('useFeedback outside FeedbackProvider')
  return ctx
}
