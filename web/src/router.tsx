import { createBrowserRouter, Outlet } from 'react-router'
import RequireAuth from './components/RequireAuth'
import EventPage from './pages/EventPage'
import EventsPage from './pages/EventsPage'
import LoginPage from './pages/LoginPage'
import NotFoundPage from './pages/NotFoundPage'
import PasswordPage from './pages/PasswordPage'
import PlanEditorPage from './pages/PlanEditorPage'
import PublicEventPlanPage from './pages/PublicEventPlanPage'
import PublicFloorPlanPage from './pages/PublicFloorPlanPage'
import PublicReservationPage from './pages/PublicReservationPage'
import ReservationFormPage from './pages/ReservationFormPage'
import UsersPage from './pages/UsersPage'

// URL scheme:
//   /                              organisations (upcoming first)
//   /o/:eventId                    one organisation: guest list (?gorunum=salon → floor plan)
//   /o/:eventId/yeni?masa=…        new booking, optionally for a table picked on the plan
//   /kayit/:id/duzenle             change a booking
//   /plan/duzenle                  move tables on the floor plan
//   /kullanicilar                  user management
//   /hesap/sifre                   change own password
//   /r/:token, /salon              public (no session); /salon/:token = one organisation's free tables
export const router = createBrowserRouter([
  { path: '/login', element: <LoginPage /> },
  { path: '/r/:token', element: <PublicReservationPage /> },
  { path: '/salon', element: <PublicFloorPlanPage /> },
  { path: '/salon/:token', element: <PublicEventPlanPage /> },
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
          { path: '/kullanicilar', element: <UsersPage /> },
          { path: '/hesap/sifre', element: <PasswordPage /> },
        ],
      },
    ],
  },
  { path: '*', element: <NotFoundPage /> },
])
