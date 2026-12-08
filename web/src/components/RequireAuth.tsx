import { Navigate, Outlet, useLocation } from 'react-router'
import { useMe } from '../api/auth'
import FullPageMessage from './FullPageMessage'

/** Route guard: renders child routes only for a signed-in user. */
export default function RequireAuth() {
  const me = useMe()
  const location = useLocation()

  if (me.isPending) return <FullPageMessage>Yükleniyor…</FullPageMessage>
  if (me.isError)
    return (
      <FullPageMessage>
        <p className="text-red-700">{me.error.message}</p>
        <button className="mt-3 underline" onClick={() => me.refetch()}>
          Tekrar dene
        </button>
      </FullPageMessage>
    )
  if (!me.data) {
    const next = location.pathname + location.search
    return <Navigate to={`/login?next=${encodeURIComponent(next)}`} replace />
  }
  return <Outlet />
}
