import { useState, type FormEvent } from 'react'
import { Navigate, useNavigate, useSearchParams } from 'react-router'
import { useLogin, useMe } from '../api/auth'
import { Alert, Button, Field, inputClass } from '../components/ui'

/** Only allow same-app paths as the post-login redirect. */
function safeNext(next: string | null) {
  return next && next.startsWith('/') && !next.startsWith('//') ? next : '/'
}

export default function LoginPage() {
  const me = useMe()
  const login = useLogin()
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

  return (
    <main className="flex min-h-full flex-col items-center justify-center gap-6 bg-paper px-4 pt-[max(1rem,env(safe-area-inset-top))] pb-8">
      <h1 className="font-display text-[32px] leading-tight font-semibold tracking-tight text-ink">Rezervasyon</h1>
      <form onSubmit={onSubmit} className="w-full max-w-sm space-y-5 rounded-[28px] bg-surface p-6">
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

        <Button type="submit" tone="primary" size="lg" className="w-full" disabled={login.isPending}>
          {login.isPending ? 'Giriş yapılıyor…' : 'Giriş yap'}
        </Button>
      </form>
    </main>
  )
}
