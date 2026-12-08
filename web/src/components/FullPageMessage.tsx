import type { ReactNode } from 'react'

export default function FullPageMessage({ children }: { children: ReactNode }) {
  return (
    <main className="flex min-h-full flex-col items-center justify-center p-6 text-center text-stone-600">
      {children}
    </main>
  )
}
