import { useChangeStatus } from '../api/reservations'
import type { Reservation } from '../api/types'
import { useFeedback } from '../components/Feedback'
import type { StatusAction } from './status'

/** Runs a status change with the app's confirm sheet (if destructive) and a toast. */
export function useStatusAction() {
  const change = useChangeStatus()
  const { toast, confirm } = useFeedback()

  async function run(r: Reservation, a: StatusAction) {
    if (a.confirm) {
      const ok = await confirm({ ...a.confirm, body: `${r.guest_name}, ${r.party_size} kişi. ${a.confirm.body}`, danger: a.tone === 'danger' })
      if (!ok) return
    }
    change.mutate(
      { id: r.id, status: a.to },
      {
        onSuccess: () => toast(`${r.guest_name} ${a.done}`),
        onError: (e) => toast(e.message, 'error'),
      },
    )
  }
  return { run, pending: change.isPending ? change.variables?.id : undefined }
}
