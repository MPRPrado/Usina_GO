import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { useAuth } from '../context/AuthContext'
import api from '../services/api'

export default function Login() {
  const [form, setForm] = useState({ email: '', senha: '' })
  const [erro, setErro] = useState('')
  const [loading, setLoading] = useState(false)
  const { login } = useAuth()
  const navigate = useNavigate()

  async function handleSubmit(e) {
    e.preventDefault()
    setLoading(true)
    try {
      const { data } = await api.post('/login', form)
      login(data.token, data.role)
      navigate(data.role === 'admin' ? '/admin' : '/dashboard')
    } catch {
      setErro('Email ou senha inválidos')
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="min-h-screen bg-gray-50 flex items-center justify-center p-4">
      <div className="w-full max-w-sm">
        <div className="text-center mb-8">
          <div className="inline-flex items-center justify-center w-14 h-14 rounded-2xl bg-green-100 mb-4">
            <span className="text-2xl">⚡</span>
          </div>
          <h1 className="text-2xl font-bold text-gray-900">GoUsina</h1>
          <p className="text-gray-400 text-sm mt-1">Usina Solar Padre Furusawa</p>
        </div>

        <form onSubmit={handleSubmit} className="bg-white border border-gray-100 rounded-2xl p-8 space-y-4 shadow-sm">
          {erro && (
            <div className="bg-red-50 border border-red-200 text-red-600 text-sm text-center py-2 px-4 rounded-xl">
              {erro}
            </div>
          )}
          <div className="space-y-1">
            <label className="text-xs text-gray-500 font-medium uppercase tracking-widest">Email</label>
            <input
              type="email"
              className="w-full bg-gray-50 border border-gray-200 focus:border-green-500 focus:bg-white text-gray-900 px-4 py-2.5 rounded-xl outline-none transition"
              value={form.email}
              onChange={e => setForm({ ...form, email: e.target.value })}
              required
            />
          </div>
          <div className="space-y-1">
            <label className="text-xs text-gray-500 font-medium uppercase tracking-widest">Senha</label>
            <input
              type="password"
              className="w-full bg-gray-50 border border-gray-200 focus:border-green-500 focus:bg-white text-gray-900 px-4 py-2.5 rounded-xl outline-none transition"
              value={form.senha}
              onChange={e => setForm({ ...form, senha: e.target.value })}
              required
            />
          </div>
          <button
            disabled={loading}
            className="w-full bg-green-600 hover:bg-green-700 disabled:opacity-50 text-white py-2.5 rounded-xl font-semibold transition mt-2"
          >
            {loading ? 'Entrando...' : 'Entrar'}
          </button>
        </form>

        <p className="text-center mt-6 text-xs text-gray-400">
          <button onClick={() => navigate('/')} className="hover:text-green-600 transition">← Voltar para o site</button>
        </p>
      </div>
    </div>
  )
}
