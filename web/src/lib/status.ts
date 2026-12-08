import type { Status } from '../api/types'

export const statusLabel: Record<Status, string> = {
  option: 'Opsiyon',
  confirmed: 'Kesin',
  cancelled: 'İptal',
}

/** Pill colours. The label is always shown too: colour is never the only signal. */
export const statusPill: Record<Status, string> = {
  option: 'bg-saffron-wash text-saffron',
  confirmed: 'bg-turq-wash text-turq',
  cancelled: 'bg-pomegranate-wash text-pomegranate',
}

export type StatusAction = {
  to: Status
  label: string
  /** toast afterwards, e.g. "Şule Işık kesinleşti" */
  done: string
  tone: 'primary' | 'turq' | 'saffron' | 'neutral' | 'danger'
  confirm?: { title: string; body: string; yes: string }
}

const cancel: StatusAction = {
  to: 'cancelled',
  label: 'İptal et',
  done: 'iptal edildi',
  tone: 'danger',
  confirm: { title: 'Kayıt iptal edilsin mi?', body: 'Masa boşa çıkar. İptal geri alınamaz.', yes: 'Evet, iptal et' },
}

/** The obvious next step (on the list row). Mirrors booking.transitions. */
export const nextAction: Partial<Record<Status, StatusAction>> = {
  option: { to: 'confirmed', label: 'Kesinleştir', done: 'kesinleşti', tone: 'turq' },
}

/** Less common steps, shown only in the reservation card. */
export const otherActions: Partial<Record<Status, StatusAction[]>> = {
  option: [cancel],
  confirmed: [{ to: 'option', label: 'Opsiyona al', done: 'opsiyona alındı', tone: 'neutral' }, cancel],
}

export const isActive = (s: Status) => s !== 'cancelled'
