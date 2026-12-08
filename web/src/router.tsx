import { createBrowserRouter, Outlet } from 'react-router'
import RequireAuth from './components/RequireAuth'
import EventPage from './pages/EventPage'
import EventsPage from './pages/EventsPage'
import LoginPage from './pages/LoginPage'
import NotFoundPage from './pages/NotFoundPage'
import PlanEditorPage from './pages/PlanEditorPage'
import PublicFloorPlanPage from './pages/PublicFloorPlanPage'
import PublicReservationPage from './pages/PublicReservationPage'
import ReservationFormPage from './pages/ReservationFormPage'

// URL scheme:
//   /                              organisations (upcoming first)
//   /o/:eventId                    one organisation: guest list (?gorunum=salon → floor plan)
//   /o/:eventId/yeni?masa=…        new booking, optionally for a table picked on the plan
//   /kayit/:id/duzenle             change a booking
//   /plan/duzenle                  move tables on the floor plan
//   /r/:token, /salon              public (no session)
export const router = createBrowserRouter([
  { path: '/login', element: <LoginPage /> },
  { path: '/r/:token', element: <PublicReservationPage /> },
  { path: '/salon', element: <PublicFloorPlanPage /> },
  {
    element: <RequireAuth />,
    children: [
      {
        element: <Outlet />,
        children: [
          { path: '/', element: <EventsPage /> },
          { path: '/o/:eventId', element: <EventPage /> },
          { path: '/o/:eventId/yeni', element: <ReservationFormPage /> },
          { path: '/kayit/:id/duzenle', element: <ReservationFormPage /> },
          { path: '/plan/duzenle', element: <PlanEditorPage /> },
        ],
      },
    ],
  },
  { path: '*', element: <NotFoundPage /> },
])
