import { Copy, Download, ImageIcon, Link2, Share2 } from 'lucide-react'
import { useEffect, useMemo, useState } from 'react'
import type { EventDetail, Table } from '../api/types'
import { availabilityCaption, eventSalonUrl, freeTables, svgToPng } from '../lib/availability'
import { useVenue } from '../lib/venue'
import { useFeedback } from './Feedback'
import Sheet from './Sheet'
import { Alert, Button } from './ui'

type Picture = { blob: Blob; url: string; file: File }

/**
 * "Müsait masaları gönder": builds a picture of the room with the tables still free,
 * ready to send to a guest who is choosing. It is made when the sheet opens, so it is
 * as current as the screen, and is built ahead of the tap on "Paylaş" because phones only
 * allow sharing straight from a tap.
 */
export default function AvailabilityShare({ d, tables }: { d: EventDetail; tables: Table[] }) {
  const [open, setOpen] = useState(false)
  const venue = useVenue()
  const { toast } = useFeedback()
  // Each opening is a new "session", so a picture is never reused after its URL was released.
  const [session, setSession] = useState(0)
  const [result, setResult] = useState<{ k: string; pic?: Picture; error?: string } | null>(null)

  const free = useMemo(() => freeTables(d, tables), [d, tables])
  // Rebuild when the set of free tables changes (someone booked meanwhile), not on every refresh.
  const key = free.map((t) => t.id).join(',')
  const caption = useMemo(
    () => availabilityCaption({ venue: venue.name, d, tables, tz: venue.timezone }),
    // eslint-disable-next-line react-hooks/exhaustive-deps -- key stands for d.occupancy and tables
    [venue.name, venue.timezone, d.event.name, d.event.date, key],
  )

  const k = `${session}|${venue.name}|${venue.timezone}|${d.event.name}|${d.event.date}|${key}`
  const current = open && result?.k === k ? result : null
  const pic = current?.pic ?? null
  const error = current?.error ?? ''

  useEffect(() => {
    if (!open) return
    let url = ''
    let cancelled = false
    ;(async () => {
      try {
        // Loaded on demand: the picture code is only needed here.
        const { availabilitySvg } = await import('../lib/availabilitySvg')
        const blob = await svgToPng(availabilitySvg({ venue: venue.name, d, tables, tz: venue.timezone }))
        if (cancelled) return
        url = URL.createObjectURL(blob)
        const file = new File([blob], `musait-masalar-${d.event.date}.png`, { type: 'image/png' })
        setResult({ k, pic: { blob, url, file } })
      } catch (e) {
        if (!cancelled) setResult({ k, error: e instanceof Error ? e.message : 'Görsel üretilemedi.' })
      }
    })()
    return () => {
      cancelled = true
      if (url) URL.revokeObjectURL(url)
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps -- key stands for d.occupancy and tables
  }, [open, k])

  const canShare = !!pic && typeof navigator.canShare === 'function' && navigator.canShare({ files: [pic.file] })
  const canCopyImage = typeof ClipboardItem !== 'undefined' && !!navigator.clipboard?.write

  async function share() {
    if (!pic) return
    try {
      await navigator.share({ files: [pic.file], text: caption })
    } catch (e) {
      if (!(e instanceof DOMException && e.name === 'AbortError')) toast('Paylaşılamadı. İndirmeyi deneyin.', 'error')
    }
  }
  async function copyImage() {
    if (!pic) return
    try {
      await navigator.clipboard.write([new ClipboardItem({ 'image/png': pic.blob })])
      toast('Görsel kopyalandı, mesaja yapıştırabilirsiniz')
    } catch {
      toast('Görsel kopyalanamadı. İndirmeyi deneyin.', 'error')
    }
  }
  async function copyLink() {
    const token = d.event.public_token
    if (!token) return
    try {
      await navigator.clipboard.writeText(eventSalonUrl(token))
      toast('Link kopyalandı: açan, güncel müsait masaları görür')
    } catch {
      toast('Kopyalanamadı', 'error')
    }
  }
  async function copyCaption() {
    try {
      await navigator.clipboard.writeText(caption)
      toast('Açıklama kopyalandı')
    } catch {
      toast('Kopyalanamadı', 'error')
    }
  }

  return (
    <>
      <Button size="lg" className="w-full" onClick={() => {
          setSession((s) => s + 1)
          setOpen(true)
        }}>
        <ImageIcon size={20} /> Müsait masaları müşteriye gönder
      </Button>
      <Sheet
        open={open}
        onClose={() => setOpen(false)}
        size="lg"
        title={
          <div>
            <h2 className="font-display text-[24px] font-semibold">Müsait masalar görseli</h2>
            <p className="text-[15px] text-ink-soft">{free.length} müsait masa · şu anki duruma göre hazırlandı</p>
          </div>
        }
      >
        <div className="mt-3 space-y-4">
          {error ? (
            <Alert>{error}</Alert>
          ) : pic ? (
            <img src={pic.url} alt="Müşteriye gönderilecek müsait masalar görseli" className="w-full rounded-2xl border border-line" />
          ) : (
            <div className="flex aspect-[857/676] items-center justify-center rounded-2xl bg-paper text-[16px] text-ink-soft">Görsel hazırlanıyor…</div>
          )}
          <p className="text-[15px] text-ink-soft">
            Görselin üzerinde ne yapılacağı yazıyor; müşteriye ayrıca bilgi vermeniz gerekmez. İsim ve telefon içermez.
          </p>
          <div className="grid gap-2.5 sm:grid-cols-2">
            {canShare && (
              <Button size="lg" tone="primary" className="sm:col-span-2" onClick={share}>
                <Share2 size={20} /> Görseli gönder (WhatsApp vb.)
              </Button>
            )}
            {!canShare && canCopyImage && (
              <Button size="lg" tone="primary" className="sm:col-span-2" disabled={!pic} onClick={copyImage}>
                <Copy size={20} /> Görseli kopyala
              </Button>
            )}
            {pic ? (
              <a
                href={pic.url}
                download={pic.file.name}
                className="inline-flex min-h-14 items-center justify-center gap-2 rounded-2xl border border-line bg-surface px-4 text-[17px] font-semibold text-ink hover:bg-paper"
              >
                <Download size={20} /> Görseli indir
              </a>
            ) : (
              <Button size="lg" disabled>
                <Download size={20} /> Görseli indir
              </Button>
            )}
            <Button size="lg" onClick={copyCaption}>
              <Copy size={20} /> Açıklamayı kopyala
            </Button>
            {d.event.public_token && (
              <Button size="lg" className="sm:col-span-2" onClick={copyLink}>
                <Link2 size={20} /> Canlı linki kopyala (açan güncel durumu görür)
              </Button>
            )}
          </div>
          <details className="rounded-2xl bg-paper px-4 py-3 text-[15px]">
            <summary className="cursor-pointer font-semibold">Görselle gidecek açıklama</summary>
            <p className="mt-2 whitespace-pre-line text-ink-soft">{caption}</p>
          </details>
        </div>
      </Sheet>
    </>
  )
}
