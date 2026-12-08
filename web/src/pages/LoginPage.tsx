import { useState, type FormEvent } from 'react'
import { Navigate, useNavigate, useSearchParams } from 'react-router'
import { useLogin, useMe } from '../api/auth'
import { usePublicFloorPlan, type PublicTable } from '../api/share'
import { Alert, Button, Field, inputClass } from '../components/ui'

/** Only allow same-app paths as the post-login redirect. */
function safeNext(next: string | null) {
  return next && next.startsWith('/') && !next.startsWith('//') ? next : '/'
}

export default function LoginPage() {
  const me = useMe()
  const login = useLogin()
  const plan = usePublicFloorPlan()
  const navigate = useNavigate()
  const [params] = useSearchParams()
  const next = safeNext(params.get('next'))
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')

  if (me.data) return <Navigate to={next} replace />

  function onSubmit(e: FormEvent) {
    e.preventDefault()
    login.mutate({ email, password }, { onSuccess: () => navigate(next, { replace: true }) })
  }

  const tables = plan.data?.tables ?? []
  const seats = tables.reduce((sum, t) => sum + t.capacity, 0)

  return (
    <main className="flex min-h-full flex-col bg-surface lg:grid lg:grid-cols-[minmax(28rem,5fr)_7fr]">
      {/* The venue's own floor plan is the brand picture: public data, no names or occupancy. */}
      <div className="flex flex-col bg-[radial-gradient(120%_90%_at_80%_0%,var(--color-iznik),var(--color-iznik-deep)_55%,#0d245c)] px-6 pt-[max(1.5rem,env(safe-area-inset-top))] pb-12 text-white lg:order-2 lg:m-3 lg:rounded-[28px] lg:p-12">
        <p className="min-h-8 font-display text-[24px] font-semibold tracking-tight lg:text-[32px]">{plan.data?.venue}</p>
        <div className="flex flex-1 items-center justify-center py-3 lg:py-10">
          <PlanArt tables={tables} />
        </div>
        <p className="hidden min-h-6 text-[16px] text-white/70 lg:block">
          {tables.length > 0 && `Salon planı: ${tables.length} masa, ${seats} kişilik`}
        </p>
      </div>

      <div className="relative -mt-6 flex flex-1 justify-center rounded-t-[28px] bg-surface px-6 pt-8 pb-[max(2rem,env(safe-area-inset-bottom))] lg:mt-0 lg:items-center lg:rounded-none lg:py-12">
        <div className="w-full max-w-sm">
          <h1 className="font-display text-[32px] leading-tight font-semibold tracking-tight text-ink">Hoş geldiniz</h1>
          <p className="mt-2 text-[16px] text-ink-soft">Rezervasyonları yönetmek için giriş yapın.</p>

          <form onSubmit={onSubmit} className="mt-8 space-y-5">
            <Field label="E-posta">
              <input
                type="email"
                autoComplete="username"
                inputMode="email"
                required
                autoFocus
                value={email}
                onChange={(e) => setEmail(e.target.value)}
                className={inputClass}
              />
            </Field>

            <Field label="Şifre">
              <input
                type="password"
                autoComplete="current-password"
                required
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                className={inputClass}
              />
            </Field>

            {login.isError && <Alert>{login.error.message}</Alert>}

            <Button type="submit" tone="primary" size="lg" className="w-full shadow-lg shadow-iznik/25" disabled={login.isPending}>
              {login.isPending ? 'Giriş yapılıyor…' : 'Giriş yap'}
            </Button>
          </form>
        </div>
      </div>
    </main>
  )
}

/** Decorative drawing of the tables, appearing once from left to right. */
function PlanArt({ tables }: { tables: PublicTable[] }) {
  // Crop to the tables so the drawing sits centred; the full sketch has empty floor.
  const pad = 40
  const xs = tables.map((t) => t.cx)
  const ys = tables.map((t) => t.cy)
  const viewBox = tables.length
    ? `${Math.min(...xs) - pad} ${Math.min(...ys) - pad} ${Math.max(...xs) - Math.min(...xs) + 2 * pad} ${Math.max(...ys) - Math.min(...ys) + 2 * pad}`
    : '0 0 857 542'

  return (
    <svg viewBox={viewBox} aria-hidden className="h-auto max-h-48 w-full lg:max-h-none lg:max-w-3xl">
      {tables.map((t) => (
        <g key={t.code} className="anim-table" style={{ animationDelay: `${Math.round(t.cx)}ms` }}>
          <g transform={`translate(${t.cx} ${t.cy}) rotate(${t.rotation})`} fill="white" fillOpacity={0.14} stroke="white" strokeOpacity={0.55} strokeWidth={1.5}>
            {t.shape === 'round' ? (
              <ellipse rx={t.width / 2} ry={t.height / 2} />
            ) : (
              <rect x={-t.width / 2} y={-t.height / 2} width={t.width} height={t.height} rx={5} />
            )}
          </g>
        </g>
      ))}
    </svg>
  )
}
