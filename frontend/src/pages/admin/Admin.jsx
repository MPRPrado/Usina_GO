import { useEffect, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { useAuth } from '../../context/useAuth'
import api from '../../services/api'
import ThemeToggle from '../../components/ThemeToggle'

const PAGE_SIZE = 25

function Paginacao({ pagina, total, setPagina }) {
  const totalPaginas = Math.ceil(total / PAGE_SIZE)
  if (totalPaginas <= 1) return null
  return (
    <div className="flex items-center justify-between mt-4">
      <p className="text-gray-500 dark:text-gray-400 text-xs">{total} medidas &mdash; página {pagina} de {totalPaginas}</p>
      <div className="flex gap-2">
        <button disabled={pagina === 1} onClick={() => setPagina(p => p - 1)}
          className="bg-white dark:bg-gray-900 hover:bg-gray-100 dark:hover:bg-gray-800 disabled:opacity-30 border border-gray-200 dark:border-gray-700 text-gray-900 dark:text-white px-3 py-1.5 rounded-xl text-xs transition">
          ← Anterior
        </button>
        <button disabled={pagina === totalPaginas} onClick={() => setPagina(p => p + 1)}
          className="bg-white dark:bg-gray-900 hover:bg-gray-100 dark:hover:bg-gray-800 disabled:opacity-30 border border-gray-200 dark:border-gray-700 text-gray-900 dark:text-white px-3 py-1.5 rounded-xl text-xs transition">
          Próxima →
        </button>
      </div>
    </div>
  )
}

export default function Admin() {
  const [inversores, setInversores] = useState([])
  const [medidas, setMedidas] = useState([])
  const [totalMedidas, setTotalMedidas] = useState(0)
  const [formInversor, setFormInversor] = useState({ nome: '', localizacao: '' })
  const [formMedida, setFormMedida] = useState({ inversor_id: '', potencia_kw: '', geracao_kwh: '' })
  const [editInversor, setEditInversor] = useState(null)
  const [editMedida, setEditMedida] = useState(null)
  const [pagina, setPagina] = useState(1)
  const { logout } = useAuth()
  const navigate = useNavigate()

  async function carregarInversores() {
    const inv = await api.get('/inversores')
    setInversores(inv.data)
  }

  async function carregarMedidas(page = 1) {
    const med = await api.get('/medidas', { params: { page, limit: PAGE_SIZE } })
    setMedidas(Array.isArray(med.data) ? med.data : [])
    setTotalMedidas(Number(med.headers['x-total-count'] || med.data?.length || 0))
  }

  useEffect(() => { carregarInversores() }, [])
  useEffect(() => { carregarMedidas(pagina) }, [pagina])

  async function salvarInversor(e) {
    e.preventDefault()
    if (editInversor) {
      await api.put(`/inversores/${editInversor}`, formInversor)
      setEditInversor(null)
    } else {
      await api.post('/inversores', formInversor)
    }
    setFormInversor({ nome: '', localizacao: '' })
    await carregarInversores()
  }

  async function salvarMedida(e) {
    e.preventDefault()
    const payload = { ...formMedida, inversor_id: parseInt(formMedida.inversor_id), potencia_kw: parseFloat(formMedida.potencia_kw), geracao_kwh: parseFloat(formMedida.geracao_kwh) }
    if (editMedida) {
      await api.put(`/medidas/${editMedida}`, payload)
      setEditMedida(null)
    } else {
      await api.post('/medidas', payload)
    }
    setFormMedida({ inversor_id: '', potencia_kw: '', geracao_kwh: '' })
    await carregarMedidas(pagina)
  }

  function iniciarEditInversor(inv) {
    setEditInversor(inv.id)
    setFormInversor({ nome: inv.nome, localizacao: inv.localizacao })
  }

  function iniciarEditMedida(med) {
    setEditMedida(med.id)
    setFormMedida({ inversor_id: med.inversor_id, potencia_kw: med.potencia_kw, geracao_kwh: med.geracao_kwh })
  }

  async function deletarInversor(id) {
    await api.delete(`/inversores/${id}`)
    await carregarInversores()
  }

  async function deletarMedida(id) {
    await api.delete(`/medidas/${id}`)
    await carregarMedidas(pagina)
  }

  const input = "bg-white dark:bg-gray-900 border border-gray-200 dark:border-gray-700 focus:border-green-500 text-gray-900 dark:text-white placeholder:text-gray-500 dark:placeholder:text-gray-400 px-3 py-2 rounded-xl outline-none transition w-full text-sm"

  return (
    <div className="min-h-screen bg-gray-50 dark:bg-gray-950 text-gray-900 dark:text-white p-4 md:p-8">
      <div className="max-w-5xl mx-auto space-y-10">

        <div className="flex flex-wrap justify-between items-center gap-3">
          <div>
            <h1 className="text-3xl font-bold">Painel Admin</h1>
            <p className="text-gray-500 dark:text-gray-400 text-sm mt-1">Gerencie inversores e medidas</p>
          </div>
          <div className="flex flex-wrap gap-2">
            <button onClick={() => navigate('/dashboard')} className="bg-white dark:bg-gray-900 hover:bg-gray-100 dark:hover:bg-gray-800 border border-gray-200 dark:border-gray-700 text-gray-900 dark:text-white px-4 py-2 rounded-xl text-sm transition">Dashboard</button>
            <ThemeToggle />
            <button onClick={logout} className="bg-white dark:bg-gray-900 hover:bg-gray-100 dark:hover:bg-gray-800 border border-gray-200 dark:border-gray-700 text-gray-900 dark:text-white px-4 py-2 rounded-xl text-sm transition">Sair</button>
          </div>
        </div>

        <section>
          <h2 className="text-base font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-widest mb-3">Inversores</h2>
          <form onSubmit={salvarInversor} className="flex flex-wrap gap-3 mb-4">
            <input placeholder="Nome" className={input} value={formInversor.nome} onChange={e => setFormInversor({ ...formInversor, nome: e.target.value })} required />
            <input placeholder="Localização" className={input} value={formInversor.localizacao} onChange={e => setFormInversor({ ...formInversor, localizacao: e.target.value })} required />
            <button className="bg-green-600 hover:bg-green-500 text-white px-4 py-2 rounded-xl text-sm font-medium whitespace-nowrap transition">
              {editInversor ? 'Atualizar' : '+ Adicionar'}
            </button>
            {editInversor && (
              <button type="button" onClick={() => { setEditInversor(null); setFormInversor({ nome: '', localizacao: '' }) }}
                className="bg-white dark:bg-gray-900 hover:bg-gray-100 dark:hover:bg-gray-800 border border-gray-200 dark:border-gray-700 text-gray-900 dark:text-white px-4 py-2 rounded-xl text-sm transition">
                Cancelar
              </button>
            )}
          </form>
          <div className="bg-white dark:bg-gray-900 border border-gray-200 dark:border-gray-800 rounded-2xl overflow-x-auto">
            <table className="w-full text-sm min-w-[500px]">
              <thead>
                <tr className="border-b border-gray-200 dark:border-gray-800">
                  <th className="p-3 text-left text-gray-500 dark:text-gray-400 font-medium">ID</th>
                  <th className="p-3 text-left text-gray-500 dark:text-gray-400 font-medium">Nome</th>
                  <th className="p-3 text-left text-gray-500 dark:text-gray-400 font-medium">Localização</th>
                  <th className="p-3 text-left text-gray-500 dark:text-gray-400 font-medium">Ações</th>
                </tr>
              </thead>
              <tbody>
                {inversores.map(inv => (
                  <tr key={inv.id} className="border-t border-gray-100 dark:border-gray-800 hover:bg-gray-50 dark:hover:bg-gray-800 transition">
                    <td className="p-3 text-gray-500 dark:text-gray-400">{inv.id}</td>
                    <td className="p-3 font-medium text-green-600 dark:text-green-400">{inv.nome}</td>
                    <td className="p-3 text-gray-700 dark:text-gray-300">{inv.localizacao}</td>
                    <td className="p-3">
                      <div className="flex gap-2">
                        <button onClick={() => iniciarEditInversor(inv)} className="bg-yellow-500/10 hover:bg-yellow-500/20 text-yellow-600 dark:text-yellow-400 border border-yellow-500/20 px-3 py-1 rounded-lg text-xs transition">Editar</button>
                        <button onClick={() => deletarInversor(inv.id)} className="bg-red-500/10 hover:bg-red-500/20 text-red-400 dark:text-red-600 border border-red-500/20 px-3 py-1 rounded-lg text-xs transition">Deletar</button>
                      </div>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </section>

        <section>
          <div className="flex justify-between items-center mb-3">
            <h2 className="text-base font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-widest">Medidas</h2>
            <button onClick={() => { setPagina(1); carregarInversores(); carregarMedidas(1) }} className="bg-white dark:bg-gray-900 hover:bg-gray-100 dark:hover:bg-gray-800 border border-gray-200 dark:border-gray-700 text-gray-900 dark:text-white px-3 py-1.5 rounded-xl text-xs transition">↻ Atualizar</button>
          </div>
          <form onSubmit={salvarMedida} className="flex flex-wrap gap-3 mb-4">
            <input placeholder="Inversor ID" type="number" className={input} value={formMedida.inversor_id} onChange={e => setFormMedida({ ...formMedida, inversor_id: e.target.value })} required />
            <input placeholder="Potência (kW)" type="number" step="0.01" className={input} value={formMedida.potencia_kw} onChange={e => setFormMedida({ ...formMedida, potencia_kw: e.target.value })} required />
            <input placeholder="Geração (kWh)" type="number" step="0.01" className={input} value={formMedida.geracao_kwh} onChange={e => setFormMedida({ ...formMedida, geracao_kwh: e.target.value })} required />
            <button className="bg-green-600 hover:bg-green-500 text-white px-4 py-2 rounded-xl text-sm font-medium whitespace-nowrap transition">
              {editMedida ? 'Atualizar' : '+ Adicionar'}
            </button>
            {editMedida && (
              <button type="button" onClick={() => { setEditMedida(null); setFormMedida({ inversor_id: '', potencia_kw: '', geracao_kwh: '' }) }}
                className="bg-white dark:bg-gray-900 hover:bg-gray-100 dark:hover:bg-gray-800 border border-gray-200 dark:border-gray-700 text-gray-900 dark:text-white px-4 py-2 rounded-xl text-sm transition">
                Cancelar
              </button>
            )}
          </form>
          <div className="bg-white dark:bg-gray-900 border border-gray-200 dark:border-gray-800 rounded-2xl overflow-x-auto">
            <table className="w-full text-sm min-w-[700px]">
              <thead>
                <tr className="border-b border-gray-200 dark:border-gray-800">
                  <th className="p-3 text-left text-gray-500 dark:text-gray-400 font-medium">ID</th>
                  <th className="p-3 text-left text-gray-500 dark:text-gray-400 font-medium">Inversor</th>
                  <th className="p-3 text-left text-gray-500 dark:text-gray-400 font-medium">Potência (kW)</th>
                  <th className="p-3 text-left text-gray-500 dark:text-gray-400 font-medium">Geração (kWh)</th>
                  <th className="p-3 text-left text-gray-500 dark:text-gray-400 font-medium">Data</th>
                  <th className="p-3 text-left text-gray-500 dark:text-gray-400 font-medium">Ações</th>
                </tr>
              </thead>
              <tbody>
                {medidas.map(m => (
                  <tr key={m.id} className="border-t border-gray-100 dark:border-gray-800 hover:bg-gray-50 dark:hover:bg-gray-800 transition">
                    <td className="p-3 text-gray-500 dark:text-gray-400">{m.id}</td>
                    <td className="p-3 font-medium dark:text-white">{m.inversor_id}</td>
                    <td className="p-3 text-yellow-600 dark:text-yellow-400">{m.potencia_kw}</td>
                    <td className="p-3 text-blue-600 dark:text-blue-400">{m.geracao_kwh}</td>
                    <td className="p-3 text-gray-500 dark:text-gray-400">{new Date(m.data).toLocaleString('pt-BR')}</td>
                    <td className="p-3">
                      <div className="flex gap-2">
                        <button onClick={() => iniciarEditMedida(m)} className="bg-yellow-500/10 hover:bg-yellow-500/20 text-yellow-600 dark:text-yellow-400 border border-yellow-500/20 px-3 py-1 rounded-lg text-xs transition">Editar</button>
                        <button onClick={() => deletarMedida(m.id)} className="bg-red-500/10 hover:bg-red-500/20 text-red-400 dark:text-red-600 border border-red-500/20 px-3 py-1 rounded-lg text-xs transition">Deletar</button>
                      </div>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
          <Paginacao pagina={pagina} total={totalMedidas} setPagina={setPagina} />
        </section>

      </div>
    </div>
  )
}
