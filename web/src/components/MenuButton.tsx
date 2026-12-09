import { useState } from 'react'
import { useNavigate } from 'react-router'
import { KeyRound, LogOut, Map, Menu, PencilRuler, Share2, Users } from 'lucide-react'
import { useLogout, useMe } from '../api/auth'
import { useFeedback } from './Feedback'
import Sheet from './Sheet'

/** The rarely-needed things live here, out of the way of the daily flow. */
export default function MenuButton({ eventToken }: { eventToken?: string } = {}) {
  const [open, setOpen] = useState(false)
  const me = useMe()
  const logout = useLogout()
  const navigate = useNavigate()
  const { toast } = useFeedback()

  const item = 'flex min-h-14 w-full items-center gap-3.5 rounded-2xl px-3 text-left text-[17px] font-medium hover:bg-paper'

  // Inside an organisation the customer link shows that organisation's free tables;
  // elsewhere it is the plain room plan.
  const planPath = eventToken ? `/salon/${eventToken}` : '/salon'

  async function copyPlanLink() {
    const url = `${location.origin}${planPath}`
    try {
      await navigator.clipboard.writeText(url)
      toast('Salon planı linki kopyalandı')
    } catch {
      toast(url)
    }
  }

  return (
    <>
      <button
        type="button"
        onClick={() => setOpen(true)}
        aria-label="Menü"
        className="flex size-12 items-center justify-center rounded-full text-ink hover:bg-surface"
      >
        <Menu size={24} />
      </button>
      <Sheet
        open={open}
        onClose={() => setOpen(false)}
        title={
          <div>
            <p className="font-display text-[22px] font-semibold">{me.data?.venue}</p>
            <p className="text-[15px] text-ink-soft">{me.data?.user.name}</p>
          </div>
        }
      >
        <div className="mt-2 space-y-1">
          <button type="button" className={item} onClick={() => { setOpen(false); navigate('/plan/duzenle') }}>
            <PencilRuler size={22} className="text-ink-soft" />
            Masaların yerini düzenle
          </button>
          <button type="button" className={item} onClick={() => { setOpen(false); window.open(planPath, '_blank') }}>
            <Map size={22} className="text-ink-soft" />
            {eventToken ? 'Müşterinin gördüğü müsait masalar' : 'Müşterinin gördüğü salon planı'}
          </button>
          <button type="button" className={item} onClick={copyPlanLink}>
            <Share2 size={22} className="text-ink-soft" />
            {eventToken ? 'Müsait masalar linkini kopyala' : 'Salon planı linkini kopyala'}
          </button>
          <div className="my-2 h-px bg-line" />
          <button type="button" className={item} onClick={() => { setOpen(false); navigate('/kullanicilar') }}>
            <Users size={22} className="text-ink-soft" />
            Kullanıcılar
          </button>
          <button type="button" className={item} onClick={() => { setOpen(false); navigate('/hesap/sifre') }}>
            <KeyRound size={22} className="text-ink-soft" />
            Şifremi değiştir
          </button>
          <div className="my-2 h-px bg-line" />
          <button
            type="button"
            className={`${item} text-pomegranate`}
            disabled={logout.isPending}
            onClick={() => logout.mutate(undefined, { onSettled: () => navigate('/login', { replace: true }) })}
          >
            <LogOut size={22} />
            Çıkış yap
          </button>
        </div>
      </Sheet>
    </>
  )
}
