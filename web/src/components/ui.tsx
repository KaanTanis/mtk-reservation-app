import type { ButtonHTMLAttributes, ReactNode } from 'react'
import type { Status } from '../api/types'
import { statusLabel, statusPill } from '../lib/status'

// Shared building blocks. Every tappable thing is at least 48px tall: staff use this
// one-handed, standing, often in low light.

type Tone = 'primary' | 'neutral' | 'danger' | 'ghost' | 'turq' | 'saffron'

const tones: Record<Tone, string> = {
  primary: 'bg-iznik text-white hover:bg-iznik-deep border-iznik',
  neutral: 'bg-surface text-ink hover:bg-paper border-line',
  danger: 'bg-surface text-pomegranate hover:bg-pomegranate-wash border-line',
  ghost: 'bg-transparent text-ink-soft hover:bg-ink/5 border-transparent',
  turq: 'bg-turq text-white hover:brightness-95 border-turq',
  saffron: 'bg-saffron-wash text-saffron hover:brightness-97 border-saffron/30',
}

const sizes = {
  sm: 'min-h-10 px-3.5 text-[15px] rounded-xl',
  md: 'min-h-12 px-5 text-[16px] rounded-2xl',
  lg: 'min-h-14 px-4 text-[17px] rounded-2xl',
}

export function Button({
  tone = 'neutral',
  size = 'md',
  className = '',
  ...props
}: ButtonHTMLAttributes<HTMLButtonElement> & { tone?: Tone; size?: keyof typeof sizes }) {
  return (
    <button
      type="button"
      {...props}
      className={`inline-flex items-center justify-center gap-2 border font-semibold transition-[background-color,filter,transform] active:scale-[0.98] focus-visible:outline-3 focus-visible:outline-offset-2 focus-visible:outline-iznik disabled:cursor-not-allowed disabled:opacity-45 ${sizes[size]} ${tones[tone]} ${className}`}
    />
  )
}

export const inputClass =
  'w-full min-h-13 rounded-2xl border border-line bg-surface px-4 py-3 text-[17px] text-ink placeholder:text-ink-soft/60 outline-none transition-colors focus:border-iznik focus:ring-3 focus:ring-iznik/15 aria-[invalid=true]:border-pomegranate aria-[invalid=true]:ring-pomegranate/15'

export function Field({
  label,
  error,
  hint,
  children,
  className = '',
}: {
  label: string
  error?: string
  hint?: ReactNode
  children: ReactNode
  className?: string
}) {
  return (
    <label className={`block space-y-1.5 ${className}`}>
      <span className="text-[15px] font-semibold text-ink">{label}</span>
      {children}
      {error ? (
        <span className="block text-[15px] text-pomegranate">{error}</span>
      ) : hint ? (
        <span className="block text-[14px] text-ink-soft">{hint}</span>
      ) : null}
    </label>
  )
}

export function StatusBadge({ status, className = '' }: { status: Status; className?: string }) {
  return (
    <span className={`inline-flex shrink-0 items-center gap-1.5 rounded-full px-2.5 py-1 text-[13px] font-semibold ${statusPill[status]} ${className}`}>
      <span className="size-1.5 rounded-full bg-current" aria-hidden />
      {statusLabel[status]}
    </span>
  )
}

export function Alert({ tone = 'error', children }: { tone?: 'error' | 'warning' | 'info'; children: ReactNode }) {
  const cls = {
    error: 'bg-pomegranate-wash text-pomegranate',
    warning: 'bg-saffron-wash text-saffron',
    info: 'bg-iznik-wash text-iznik-deep',
  }[tone]
  return (
    <div role={tone === 'error' ? 'alert' : 'status'} className={`rounded-2xl px-4 py-3 text-[15px] font-medium ${cls}`}>
      {children}
    </div>
  )
}

/** Centered message for loading / empty / error states. */
export function Placeholder({ children }: { children: ReactNode }) {
  return <div className="px-6 py-16 text-center text-[16px] text-ink-soft">{children}</div>
}
