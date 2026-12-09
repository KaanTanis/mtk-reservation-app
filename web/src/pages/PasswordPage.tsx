import { useState, type FormEvent } from 'react'
import { Link, useNavigate } from 'react-router'
import { ArrowLeft } from 'lucide-react'
import { ApiError } from '../api/client'
import { useChangeOwnPassword } from '../api/users'
import type { ValidationDetails } from '../api/types'
import { useFeedback } from '../components/Feedback'
import { Alert, Button, Field, inputClass } from '../components/ui'

type Fields = { current_password?: string; new_password?: string; repeat?: string }

export default function PasswordPage() {
  const change = useChangeOwnPassword()
  const navigate = useNavigate()
  const { toast } = useFeedback()
  const [current, setCurrent] = useState('')
  const [next, setNext] = useState('')
  const [repeat, setRepeat] = useState('')
  const [fields, setFields] = useState<Fields>({})
  const [error, setError] = useState('')

  function onSubmit(e: FormEvent) {
    e.preventDefault()
    setError('')
    if (next !== repeat) {
      setFields({ repeat: 'Şifreler aynı değil.' })
      return
    }
    setFields({})
    change.mutate(
      { current_password: current, new_password: next },
      {
        onSuccess: () => {
          toast('Şifreniz değiştirildi. Diğer cihazlardaki oturumlar kapatıldı.')
          navigate('/', { replace: true })
        },
        onError: (e) => {
          if (e instanceof ApiError && (e.code === 'validation' || e.code === 'wrong_password')) {
            setFields((e.details as ValidationDetails | undefined)?.fields ?? {})
          } else {
            setError(e.message)
          }
        },
      },
    )
  }

  return (
    <main className="mx-auto flex min-h-full w-full max-w-xl flex-col gap-5 bg-paper px-4 pt-[max(1rem,env(safe-area-inset-top))] pb-10">
      <Link to="/" className="inline-flex min-h-12 items-center gap-2 text-[16px] font-semibold text-iznik">
        <ArrowLeft size={20} aria-hidden />
        Ana sayfa
      </Link>
      <h1 className="font-display text-[30px] leading-tight font-semibold tracking-tight text-ink">Şifremi değiştir</h1>

      <form onSubmit={onSubmit} className="space-y-5 rounded-[28px] bg-surface p-5">
        <Field label="Mevcut şifre" error={fields.current_password}>
          <input
            type="password"
            autoComplete="current-password"
            required
            value={current}
            onChange={(e) => setCurrent(e.target.value)}
            aria-invalid={!!fields.current_password}
            className={inputClass}
          />
        </Field>
        <Field label="Yeni şifre" error={fields.new_password} hint="En az 8 karakter.">
          <input
            type="password"
            autoComplete="new-password"
            required
            value={next}
            onChange={(e) => setNext(e.target.value)}
            aria-invalid={!!fields.new_password}
            className={inputClass}
          />
        </Field>
        <Field label="Yeni şifre (tekrar)" error={fields.repeat}>
          <input
            type="password"
            autoComplete="new-password"
            required
            value={repeat}
            onChange={(e) => setRepeat(e.target.value)}
            aria-invalid={!!fields.repeat}
            className={inputClass}
          />
        </Field>
        {error && <Alert>{error}</Alert>}
        <Button type="submit" tone="primary" size="lg" className="w-full" disabled={change.isPending}>
          {change.isPending ? 'Kaydediliyor…' : 'Şifreyi değiştir'}
        </Button>
      </form>
    </main>
  )
}
