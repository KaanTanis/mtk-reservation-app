import { useEffect, type ReactNode } from 'react'

/**
 * Shell for customer-facing pages: no staff navigation, no session. Adds a robots meta
 * (the server also sends X-Robots-Tag) and a plain page title.
 */
export default function PublicLayout({ title, children }: { title: string; children: ReactNode }) {
  useEffect(() => {
    document.title = title
    const meta = document.createElement('meta')
    meta.name = 'robots'
    meta.content = 'noindex, nofollow, noarchive'
    document.head.appendChild(meta)
    return () => meta.remove()
  }, [title])
  return <main className="mx-auto min-h-full max-w-3xl space-y-5 bg-paper px-4 pt-[max(1rem,env(safe-area-inset-top))] pb-8 text-ink sm:px-6">{children}</main>
}
