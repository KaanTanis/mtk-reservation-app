import { MutationCache, QueryCache, QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { RouterProvider } from 'react-router'
import { FeedbackProvider } from './components/Feedback'
import { meKey } from './api/auth'
import { isUnauthorized } from './api/client'
import './index.css'
import { router } from './router'

// Any 401 means the session ended (expired, logged out elsewhere, user disabled):
// drop the cached user so RequireAuth redirects to /login.
const onError = (e: unknown) => {
  if (isUnauthorized(e)) queryClient.setQueryData(meKey, null)
}

const queryClient = new QueryClient({
  queryCache: new QueryCache({ onError }),
  mutationCache: new MutationCache({ onError }),
  defaultOptions: {
    queries: {
      refetchInterval: 15_000,
      retry: (count, e) => !isUnauthorized(e) && count < 1,
    },
  },
})

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <QueryClientProvider client={queryClient}>
      <FeedbackProvider>
        <RouterProvider router={router} />
      </FeedbackProvider>
    </QueryClientProvider>
  </StrictMode>,
)
