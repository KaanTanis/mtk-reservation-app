import { Link } from 'react-router'

export default function NotFoundPage() {
  return (
    <main className="mx-auto flex min-h-full max-w-md flex-col justify-center gap-4 p-6">
      <h1 className="text-xl font-semibold">Sayfa bulunamadı</h1>
      <Link to="/" className="text-blue-700 underline">
        Ana sayfaya dön
      </Link>
    </main>
  )
}
