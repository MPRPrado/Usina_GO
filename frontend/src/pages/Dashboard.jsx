import { useEffect, useState } from 'react'
import { useAuth } from '../context/useAuth'
import { useNavigate } from 'react-router-dom'
import api from '../services/api'
import ThemeToggle from '../components/ThemeToggle'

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

export default function Dashboard() {
  const [inversores, setInversores] = useState([])
  const [medidas, setMedidas] = useState([])
  const [totalMedidas, setTotalMedidas] = useState(0)
  const [relatoriosMensais, setRelatoriosMensais] = useState([])
  const [pagina, setPagina] = useState(1)
  const { logout, isAdmin } = useAuth()
  const navigate = useNavigate()

  function carregarResumo() {
    api.get('/inversores').then(r => setInversores(r.data))
    api.get('/relatorios/mensais').then(r => setRelatoriosMensais(r.data)).catch(() => setRelatoriosMensais([]))
  }

  function carregarMedidas(page = 1) {
    api.get('/medidas', { params: { page, limit: PAGE_SIZE } }).then((r) => {
      setMedidas(Array.isArray(r.data) ? r.data : [])
      setTotalMedidas(Number(r.headers['x-total-count'] || r.data?.length || 0))
    })
  }

  useEffect(() => { carregarResumo() }, [])
  useEffect(() => { carregarMedidas(pagina) }, [pagina])

  const totalGeracaoRelatorio = relatoriosMensais.reduce((s, m) => s + Number(m.geracao_mensal_realizada || 0), 0)
  const totalGeracaoMedidas = medidas.reduce((s, m) => s + Number(m.geracao_kwh || 0), 0)
  const totalGeracao = (totalGeracaoRelatorio > 0 ? totalGeracaoRelatorio : totalGeracaoMedidas).toFixed(1)
  const mediaPotencia = medidas.length ? (medidas.reduce((s, m) => s + m.potencia_kw, 0) / medidas.length).toFixed(1) : 0

  return (
    <div className="min-h-screen bg-gray-50 dark:bg-gray-950 text-gray-900 dark:text-white p-4 md:p-8">
      <div className="max-w-5xl mx-auto space-y-8">

        <div className="flex flex-wrap justify-between items-center gap-3">
          <div>
            <h1 className="text-3xl font-bold">GoUsina</h1>
            <p className="text-gray-500 dark:text-gray-400 text-sm mt-1">Monitoramento de usina solar</p>
          </div>
          <div className="flex flex-wrap gap-2">
            {isAdmin && (
              <button onClick={() => navigate('/admin')} className="bg-green-600 hover:bg-green-500 text-white px-4 py-2 rounded-xl text-sm font-medium transition">
                Admin
              </button>
            )}
            <button onClick={() => navigate('/graficos')} className="bg-blue-600 hover:bg-blue-500 text-white px-4 py-2 rounded-xl text-sm font-medium transition">
              Gráficos
            </button>
            <button onClick={() => navigate('/relatorio')} className="bg-yellow-600 hover:bg-yellow-500 text-white px-4 py-2 rounded-xl text-sm font-medium transition">
              Relatório
            </button>
            <ThemeToggle />
            <button onClick={logout} className="bg-white dark:bg-gray-900 hover:bg-gray-100 dark:hover:bg-gray-800 border border-gray-200 dark:border-gray-700 text-gray-900 dark:text-white px-4 py-2 rounded-xl text-sm transition">
              Sair
            </button>
          </div>
        </div>

        <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
          <div className="bg-white dark:bg-gray-900 border border-gray-200 dark:border-gray-800 rounded-2xl p-5">
            <p className="text-gray-500 dark:text-gray-400 text-xs uppercase tracking-widest mb-1">Inversores</p>
            <p className="text-4xl font-bold text-green-600 dark:text-green-400">{inversores.length}</p>
          </div>
          <div className="bg-white dark:bg-gray-900 border border-gray-200 dark:border-gray-800 rounded-2xl p-5">
            <p className="text-gray-500 dark:text-gray-400 text-xs uppercase tracking-widest mb-1">Geração Total</p>
            <p className="text-4xl font-bold text-blue-600 dark:text-blue-400">{totalGeracao} <span className="text-lg font-normal text-gray-500 dark:text-gray-400">kWh</span></p>
          </div>
          <div className="bg-white dark:bg-gray-900 border border-gray-200 dark:border-gray-800 rounded-2xl p-5">
            <p className="text-gray-500 dark:text-gray-400 text-xs uppercase tracking-widest mb-1">Potência Média</p>
            <p className="text-4xl font-bold text-yellow-600 dark:text-yellow-400">{mediaPotencia} <span className="text-lg font-normal text-gray-500 dark:text-gray-400">kW</span></p>
          </div>
        </div>

        <section>
          <h2 className="text-base font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-widest mb-3">Inversores</h2>
          <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
            {inversores.map(inv => (
              <div key={inv.id} className="bg-white dark:bg-gray-900 border border-gray-200 dark:border-gray-800 hover:border-green-800 dark:hover:border-green-400 rounded-2xl p-5 transition">
                <div className="flex items-center gap-2 mb-1">
                  <span className="w-2 h-2 rounded-full bg-green-400 inline-block"></span>
                  <p className="text-green-600 dark:text-green-400 font-semibold">{inv.nome}</p>
                </div>
                <p className="text-gray-500 dark:text-gray-400 text-sm">{inv.localizacao}</p>
              </div>
            ))}
          </div>
        </section>

        <section>
          <div className="flex justify-between items-center mb-3">
            <h2 className="text-base font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-widest">Medidas Recentes</h2>
            <button onClick={() => { setPagina(1); carregarResumo(); carregarMedidas(1) }} className="bg-white dark:bg-gray-900 hover:bg-gray-100 dark:hover:bg-gray-800 border border-gray-200 dark:border-gray-700 text-gray-900 dark:text-white px-3 py-1.5 rounded-xl text-xs transition">↻ Atualizar</button>
          </div>
          <div className="bg-white dark:bg-gray-900 border border-gray-200 dark:border-gray-800 rounded-2xl overflow-x-auto">
            <table className="w-full text-sm min-w-[600px]">
              <thead>
                <tr className="border-b border-gray-200 dark:border-gray-800">
                  <th className="p-4 text-left text-gray-500 dark:text-gray-400 font-medium">ID</th>
                  <th className="p-4 text-left text-gray-500 dark:text-gray-400 font-medium">Inversor</th>
                  <th className="p-4 text-left text-gray-500 dark:text-gray-400 font-medium">Potência (kW)</th>
                  <th className="p-4 text-left text-gray-500 dark:text-gray-400 font-medium">Geração (kWh)</th>
                  <th className="p-4 text-left text-gray-500 dark:text-gray-400 font-medium">Data</th>
                </tr>
              </thead>
              <tbody>
                {medidas.map((m, i) => (
                  <tr key={m.id} className={`border-t border-gray-100 dark:border-gray-800 hover:bg-gray-50 dark:hover:bg-gray-800 transition ${i % 2 === 0 ? '' : 'bg-gray-50 dark:bg-gray-900/50'}`}>
                    <td className="p-4 text-gray-500 dark:text-gray-400">{m.id}</td>
                    <td className="p-4 font-medium dark:text-white">{m.inversor_id}</td>
                    <td className="p-4 text-yellow-600 dark:text-yellow-400">{m.potencia_kw}</td>
                    <td className="p-4 text-blue-600 dark:text-blue-400">{m.geracao_kwh}</td>
                    <td className="p-4 text-gray-500 dark:text-gray-400">{new Date(m.data).toLocaleString('pt-BR')}</td>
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
