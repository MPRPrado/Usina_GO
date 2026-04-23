import { Navigate } from 'react-router-dom'
import { useAuth } from '../context/useAuth'

export default function PrivateRoute({ children, adminOnly = false }) {
  const { token, isAdmin } = useAuth()

  if (!token) return <Navigate to="/login" />
  if (adminOnly && !isAdmin) return <Navigate to="/" />

  return children
}
