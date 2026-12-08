import { useState } from 'react'
import { Copy, Link2, MessageCircle, Send } from 'lucide-react'
import { useCreateShare, useRevokeShare, useShareStatus } from '../api/share'
import type { Reservation } from '../api/types'
import { longDate, stamp } from '../lib/dates'
import { tableCodes } from '../lib/tables'
import { useFeedback } from './Feedback'
import { Button } from './ui'

/**
 * "Send to guest": a link showing the booking and the guest's table on the floor plan.
 * Only a hash is stored server-side, so the link is shown once, right after creation;
 * making a new one turns the old one off.
 */
export default function ShareSection({ r, venue, tz, eventName, eventDate }: { r: Reservation; venue: string; tz: string; eventName: string; eventDate: string }) {
  const status = useShareStatus(r.id)
  const create = useCreateShare(r.id)
  const revoke = useRevokeShare(r.id)
  const { toast, confirm } = useFeedback()
  const [url, setUrl] = useState<string | null>(null)

  const first = r.guest_name.split(/\s+/)[0]
  const message = (link: string) =>
    `Merhaba ${first}, ${venue} ${eventName} (${longDate(eventDate)}) rezervasyonunuz: ${r.party_size} kişi, masa ${tableCodes(r.tables)}. Ayrıntılar ve masanızın yeri: ${link}`
  const waHref = (link: string) => `https://wa.me/${r.phone_normalized.replace(/^\+/, '')}?text=${encodeURIComponent(message(link))}`

  async function make() {
    if (status.data?.active) {
      const ok = await confirm({ title: 'Yeni link oluşturulsun mu?', body: 'Daha önce gönderdiğiniz link çalışmaz hale gelir.', yes: 'Yeni link oluştur' })
      if (!ok) return
    }
    create.mutate(undefined, { onSuccess: (s) => setUrl(s.url), onError: (e) => toast(e.message, 'error') })
  }
  async function cancel() {
    const ok = await confirm({ title: 'Link kapatılsın mı?', body: 'Misafir linki açamaz hale gelir.', yes: 'Linki kapat', danger: true })
    if (!ok) return
    revoke.mutate(undefined, { onSuccess: () => { setUrl(null); toast('Link kapatıldı') }, onError: (e) => toast(e.message, 'error') })
  }
  async function copy(link: string) {
    try {
      await navigator.clipboard.writeText(link)
      toast('Link kopyalandı')
    } catch {
      toast(link)
    }
  }

  const active = status.data?.active
  const busy = create.isPending || revoke.isPending

  return (
    <section className="space-y-3 rounded-2xl border border-line p-4">
      <h3 className="flex items-center gap-2 text-[16px] font-semibold">
        <Send size={18} className="text-iznik" /> Misafire gönder
      </h3>
      {url ? (
        <div className="space-y-2.5">
          <a href={waHref(url)} target="_blank" rel="noopener noreferrer" className="flex min-h-14 w-full items-center justify-center gap-2 rounded-2xl bg-[#1f9d55] text-[17px] font-semibold text-white">
            <MessageCircle size={20} /> WhatsApp ile gönder
          </a>
          <div className="grid grid-cols-2 gap-2.5">
            <Button size="lg" onClick={() => copy(url)}>
              <Copy size={18} /> Kopyala
            </Button>
            {'share' in navigator ? (
              <Button size="lg" onClick={() => navigator.share({ title: venue, text: message(url) }).catch(() => {})}>
                <Send size={18} /> Paylaş
              </Button>
            ) : (
              <Button size="lg" tone="danger" onClick={cancel} disabled={busy}>Linki kapat</Button>
            )}
          </div>
          <p className="text-[14px] text-ink-soft">Bu link sadece şimdi gösterilir. Sonra gerekirse yeni link oluşturun.</p>
        </div>
      ) : (
        <>
          <p className="text-[15px] text-ink-soft">
            {active
              ? `Link gönderildi (${stamp(status.data!.created_at!, tz)}). ${status.data!.last_accessed_at ? `Misafir açtı: ${stamp(status.data!.last_accessed_at, tz)}.` : 'Henüz açılmadı.'}`
              : 'Misafir rezervasyonunu ve masasının salondaki yerini görür. Telefon ve ekip notu görünmez.'}
          </p>
          <div className="flex flex-wrap gap-2.5">
            <Button size="lg" tone="primary" onClick={make} disabled={busy} className="flex-1">
              <Link2 size={18} /> {active ? 'Yeni link oluştur' : 'Link oluştur'}
            </Button>
            {active && (
              <Button size="lg" tone="danger" onClick={cancel} disabled={busy}>
                Kapat
              </Button>
            )}
          </div>
        </>
      )}
    </section>
  )
}
