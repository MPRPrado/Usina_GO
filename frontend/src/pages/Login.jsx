import { useEffect, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { useAuth } from '../context/useAuth'
import api from '../services/api'
import ThemeToggle from '../components/ThemeToggle'

export default function Login() {
  const [form, setForm] = useState({ email: '', senha: '', database: '' })
  const [ambientes, setAmbientes] = useState([])
  const [erro, setErro] = useState('')
  const [loading, setLoading] = useState(false)
  const { login } = useAuth()
  const navigate = useNavigate()

  useEffect(() => {
    let active = true

    api.get('/ambientes')
      .then(({ data }) => {
        if (!active) return
        const rows = Array.isArray(data) ? data : []
        setAmbientes(rows)
        if (rows.length === 1) {
          setForm(prev => ({ ...prev, database: rows[0].name }))
        }
      })
      .catch(() => {
        if (!active) return
        setAmbientes([])
      })

    return () => {
      active = false
    }
  }, [])

  async function handleSubmit(e) {
    e.preventDefault()
    setErro('')
    setLoading(true)

    try {
      const { data } = await api.post('/login', form)
      login(data.token, data.role)
      navigate(data.role === 'admin' ? '/admin' : '/dashboard')
    } catch (error) {
      const backendMessage = error?.response?.data?.erro
      if (backendMessage) {
        setErro(backendMessage)
      } else {
        setErro('Nao foi possivel conectar ao servidor. Confira backend, porta e CORS.')
      }
    } finally {
      setLoading(false)
    }
  }

  function updateField(field, value) {
    setErro('')
    setForm(prev => ({ ...prev, [field]: value }))
  }

  return (
    <div className="min-h-screen bg-gray-50 dark:bg-gray-950 flex items-center justify-center p-4">
      <div className="absolute right-5 top-5">
        <ThemeToggle />
      </div>

      <div className="w-full max-w-sm">
        <div className="text-center mb-8">
          <div className="inline-flex items-center justify-center w-14 h-14 rounded-2xl bg-green-100 dark:bg-green-900/30 mb-4">
            <span className="text-2xl">+</span>
          </div>
          <h1 className="text-2xl font-bold text-gray-900 dark:text-white">GoUsina</h1>
          <p className="text-gray-400 dark:text-gray-500 text-sm mt-1">Selecione a usina e entre no sistema</p>
        </div>

        <form onSubmit={handleSubmit} className="bg-white dark:bg-gray-900 border border-gray-100 dark:border-gray-800 rounded-2xl p-8 space-y-4 shadow-sm">
          {erro && (
            <div className="bg-red-50 dark:bg-red-950/30 border border-red-200 dark:border-red-900 text-red-600 dark:text-red-400 text-sm text-center py-2 px-4 rounded-xl">
              {erro}
            </div>
          )}

          <div className="space-y-1">
            <label className="text-xs text-gray-500 dark:text-gray-400 font-medium uppercase tracking-widest">Usina</label>
            <select
              className="w-full bg-gray-50 dark:bg-gray-950 border border-gray-200 dark:border-gray-700 focus:border-green-500 focus:bg-white dark:focus:bg-gray-900 text-gray-900 dark:text-white px-4 py-2.5 rounded-xl outline-none transition"
              value={form.database}
              onChange={e => updateField('database', e.target.value)}
              required={ambientes.length > 0}
            >
              <option value="">Selecione</option>
              {ambientes.map(item => (
                <option key={item.name} value={item.name}>{item.label}</option>
              ))}
            </select>
          </div>

          <div className="space-y-1">
            <label className="text-xs text-gray-500 dark:text-gray-400 font-medium uppercase tracking-widest">Email ou usuario</label>
            <input
              type="text"
              className="w-full bg-gray-50 dark:bg-gray-950 border border-gray-200 dark:border-gray-700 focus:border-green-500 focus:bg-white dark:focus:bg-gray-900 text-gray-900 dark:text-white px-4 py-2.5 rounded-xl outline-none transition"
              value={form.email}
              onChange={e => updateField('email', e.target.value)}
              required
            />
          </div>

          <div className="space-y-1">
            <label className="text-xs text-gray-500 dark:text-gray-400 font-medium uppercase tracking-widest">Senha</label>
            <input
              type="password"
              className="w-full bg-gray-50 dark:bg-gray-950 border border-gray-200 dark:border-gray-700 focus:border-green-500 focus:bg-white dark:focus:bg-gray-900 text-gray-900 dark:text-white px-4 py-2.5 rounded-xl outline-none transition"
              value={form.senha}
              onChange={e => updateField('senha', e.target.value)}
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

        <p className="text-center mt-6 text-xs text-gray-400 dark:text-gray-500">
          <button onClick={() => navigate('/')} className="hover:text-green-600 dark:hover:text-green-400 transition">
            Voltar para o site
          </button>
        </p>
      </div>
    </div>
  )
}
