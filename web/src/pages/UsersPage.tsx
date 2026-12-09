import { useState, type FormEvent } from 'react'
import { Link } from 'react-router'
import { ArrowLeft, KeyRound, Plus, UserCheck, UserX } from 'lucide-react'
import { useMe } from '../api/auth'
import { ApiError } from '../api/client'
import { useCreateUser, useResetUserPassword, useSetUserActive, useUsers, type Account } from '../api/users'
import type { ValidationDetails } from '../api/types'
import { useFeedback } from '../components/Feedback'
import Sheet from '../components/Sheet'
import { Alert, Button, Field, Placeholder, inputClass } from '../components/ui'

/** Shared by both sheets: split an API error into per-field messages or one general message. */
function useFormError() {
  const [fields, setFields] = useState<Record<string, string>>({})
  const [error, setError] = useState('')
  return {
    fields,
    error,
    clear: () => {
      setFields({})
      setError('')
    },
    fail: (e: Error) => {
      const f = e instanceof ApiError ? (e.details as ValidationDetails | undefined)?.fields : undefined
      if (f) {
        setFields(f)
        setError('')
      } else {
        setFields({})
        setError(e.message)
      }
    },
  }
}

function AddUserSheet({ onClose }: { onClose: () => void }) {
  const create = useCreateUser()
  const { toast } = useFeedback()
  const form = useFormError()
  const [name, setName] = useState('')
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')

  function onSubmit(e: FormEvent) {
    e.preventDefault()
    form.clear()
    create.mutate(
      { name: name.trim(), email: email.trim(), password },
      {
        onSuccess: (u) => {
          toast(`${u.name} eklendi`)
          onClose()
        },
        onError: form.fail,
      },
    )
  }

  return (
    <Sheet open onClose={onClose} title={<h2 className="font-display text-[22px] font-semibold">Yeni kullanıcı</h2>}>
      <form onSubmit={onSubmit} className="mt-3 space-y-4">
        <Field label="Ad soyad" error={form.fields.name}>
          <input required autoFocus value={name} onChange={(e) => setName(e.target.value)} aria-invalid={!!form.fields.name} className={inputClass} />
        </Field>
        <Field label="E-posta" error={form.fields.email}>
          <input
            type="email"
            inputMode="email"
            autoComplete="off"
            required
            value={email}
            onChange={(e) => setEmail(e.target.value)}
            aria-invalid={!!form.fields.email}
            className={inputClass}
          />
        </Field>
        <Field label="Şifre" error={form.fields.password} hint="En az 8 karakter. Kişiye iletin; kendisi sonra değiştirebilir.">
          <input
            type="text"
            autoComplete="off"
            required
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            aria-invalid={!!form.fields.password}
            className={inputClass}
          />
        </Field>
        {form.error && <Alert>{form.error}</Alert>}
        <Button type="submit" tone="primary" size="lg" className="w-full" disabled={create.isPending}>
          {create.isPending ? 'Ekleniyor…' : 'Kullanıcıyı ekle'}
        </Button>
      </form>
    </Sheet>
  )
}

function ResetPasswordSheet({ user, onClose }: { user: Account; onClose: () => void }) {
  const reset = useResetUserPassword()
  const { toast } = useFeedback()
  const form = useFormError()
  const [password, setPassword] = useState('')

  function onSubmit(e: FormEvent) {
    e.preventDefault()
    form.clear()
    reset.mutate(
      { id: user.id, password },
      {
        onSuccess: () => {
          toast(`${user.name} için yeni şifre belirlendi`)
          onClose()
        },
        onError: form.fail,
      },
    )
  }

  return (
    <Sheet
      open
      onClose={onClose}
      title={
        <div>
          <h2 className="font-display text-[22px] font-semibold">Şifre sıfırla</h2>
          <p className="text-[15px] text-ink-soft">{user.name}</p>
        </div>
      }
    >
      <form onSubmit={onSubmit} className="mt-3 space-y-4">
        <Field label="Yeni şifre" error={form.fields.password} hint="Kullanıcının açık oturumları kapatılır.">
          <input
            type="text"
            autoComplete="off"
            required
            autoFocus
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            aria-invalid={!!form.fields.password}
            className={inputClass}
          />
        </Field>
        {form.error && <Alert>{form.error}</Alert>}
        <Button type="submit" tone="primary" size="lg" className="w-full" disabled={reset.isPending}>
          {reset.isPending ? 'Kaydediliyor…' : 'Şifreyi belirle'}
        </Button>
      </form>
    </Sheet>
  )
}

export default function UsersPage() {
  const me = useMe()
  const users = useUsers()
  const setActive = useSetUserActive()
  const { toast, confirm } = useFeedback()
  const [adding, setAdding] = useState(false)
  const [resetting, setResetting] = useState<Account | null>(null)

  async function toggle(u: Account) {
    if (u.active) {
      const ok = await confirm({
        title: `${u.name} kapatılsın mı?`,
        body: 'Giriş yapamaz ve açık oturumları kapanır. İstediğiniz zaman tekrar açabilirsiniz.',
        yes: 'Evet, kapat',
        danger: true,
      })
      if (!ok) return
    }
    setActive.mutate(
      { id: u.id, active: !u.active },
      {
        onSuccess: () => toast(u.active ? `${u.name} kapatıldı` : `${u.name} tekrar açıldı`),
        onError: (e) => toast(e.message, 'error'),
      },
    )
  }

  const list = users.data?.users ?? []
  const myId = me.data?.user.id

  return (
    <main className="mx-auto flex min-h-full w-full max-w-xl flex-col gap-5 bg-paper px-4 pt-[max(1rem,env(safe-area-inset-top))] pb-10">
      <Link to="/" className="inline-flex min-h-12 items-center gap-2 text-[16px] font-semibold text-iznik">
        <ArrowLeft size={20} aria-hidden />
        Ana sayfa
      </Link>
      <h1 className="font-display text-[30px] leading-tight font-semibold tracking-tight text-ink">Kullanıcılar</h1>
      <p className="-mt-3 text-[16px] text-ink-soft">Giriş yapabilen herkes her şeyi yönetebilir.</p>

      <Button tone="primary" size="lg" className="w-full" onClick={() => setAdding(true)}>
        <Plus size={22} />
        Yeni kullanıcı
      </Button>

      {users.isPending ? (
        <Placeholder>Yükleniyor…</Placeholder>
      ) : users.isError ? (
        <Placeholder>{users.error.message}</Placeholder>
      ) : (
        <ul className="space-y-3">
          {list.map((u) => (
            <li key={u.id} className={`rounded-[22px] bg-surface p-4 ${u.active ? '' : 'opacity-70'}`}>
              <div className="flex items-start justify-between gap-3">
                <div className="min-w-0">
                  <p className="truncate text-[17px] font-semibold text-ink">{u.name}</p>
                  <p className="truncate text-[15px] text-ink-soft">{u.email}</p>
                </div>
                {u.id === myId ? (
                  <span className="shrink-0 rounded-full bg-iznik-wash px-2.5 py-1 text-[13px] font-semibold text-iznik-deep">Siz</span>
                ) : !u.active ? (
                  <span className="shrink-0 rounded-full bg-paper px-2.5 py-1 text-[13px] font-semibold text-ink-soft">Kapalı</span>
                ) : null}
              </div>
              {u.id === myId ? (
                <div className="mt-3">
                  <Link
                    to="/hesap/sifre"
                    className="inline-flex min-h-10 items-center gap-2 rounded-xl border border-line bg-surface px-3.5 text-[15px] font-semibold text-ink hover:bg-paper"
                  >
                    <KeyRound size={18} />
                    Şifremi değiştir
                  </Link>
                </div>
              ) : (
                <div className="mt-3 flex flex-wrap gap-2">
                  <Button size="sm" onClick={() => setResetting(u)}>
                    <KeyRound size={18} />
                    Şifre sıfırla
                  </Button>
                  <Button size="sm" tone={u.active ? 'danger' : 'neutral'} disabled={setActive.isPending} onClick={() => toggle(u)}>
                    {u.active ? <UserX size={18} /> : <UserCheck size={18} />}
                    {u.active ? 'Kapat' : 'Tekrar aç'}
                  </Button>
                </div>
              )}
            </li>
          ))}
        </ul>
      )}

      {adding && <AddUserSheet onClose={() => setAdding(false)} />}
      {resetting && <ResetPasswordSheet user={resetting} onClose={() => setResetting(null)} />}
    </main>
  )
}
