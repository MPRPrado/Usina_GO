import { useEffect, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import api from '../services/api'
import ThemeToggle from '../components/ThemeToggle'
import { useTheme } from '../context/useTheme'
import {
  ResponsiveContainer, LineChart, Line, BarChart, Bar,
  XAxis, YAxis, CartesianGrid, Tooltip
} from 'recharts'

function agruparDiario(medidas) {
  const mapa = {}
  medidas.forEach(m => {
    const dia = new Date(m.data).toLocaleDateString('pt-BR')
    if (!mapa[dia]) mapa[dia] = { dia, potencia: 0, geracao: 0, count: 0 }
    mapa[dia].potencia += m.potencia_kw
    mapa[dia].geracao += m.geracao_kwh
    mapa[dia].count++
  })
  return Object.values(mapa)
    .map(d => ({ ...d, potencia: +(d.potencia / d.count).toFixed(2), geracao: +d.geracao.toFixed(2) }))
    .slice(-30)
}

function agruparMensal(medidas) {
  const mapa = {}
  medidas.forEach(m => {
    const mes = new Date(m.data).toLocaleDateString('pt-BR', { month: 'short', year: '2-digit' })
    if (!mapa[mes]) mapa[mes] = { mes, potencia: 0, geracao: 0, count: 0 }
    mapa[mes].potencia += m.potencia_kw
    mapa[mes].geracao += m.geracao_kwh
    mapa[mes].count++
  })
  return Object.values(mapa)
    .map(d => ({ ...d, potencia: +(d.potencia / d.count).toFixed(2), geracao: +d.geracao.toFixed(2) }))
}

function TooltipCustom({ active, payload, label, cor, dark }) {
  if (!active || !payload?.length) return null
  return (
    <div style={{
      backgroundColor: dark ? '#0f172a' : '#ffffff',
      border: `1px solid ${dark ? '#1e293b' : '#e2e8f0'}`,
      borderRadius: 10, padding: '10px 16px'
    }}>
      <p style={{ color: dark ? '#94a3b8' : '#64748b', fontSize: 12, marginBottom: 4 }}>{label}</p>
      <p style={{ color: cor, fontWeight: 700, fontSize: 15 }}>{payload[0].value} <span style={{ fontWeight: 400, fontSize: 12 }}>{payload[0].name}</span></p>
    </div>
  )
}

function ChartCard({ title, children }) {
  return (
    <section>
      <h2 className="text-base font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-widest mb-3">{title}</h2>
      <div className="bg-white dark:bg-gray-900 border border-gray-200 dark:border-gray-800 rounded-2xl p-5 shadow-lg" onMouseDown={e => e.preventDefault()}>
        {children}
      </div>
    </section>
  )
}

export default function Graficos() {
  const [diario, setDiario] = useState([])
  const [mensal, setMensal] = useState([])
  const navigate = useNavigate()
  const { dark } = useTheme()

  const tickColor = dark ? '#94a3b8' : '#111111'
  const gridColor = dark ? '#1e293b' : '#e2e8f0'

  useEffect(() => {
    const start = new Date()
    start.setDate(start.getDate() - 90)

    Promise.all([
      api.get('/medidas', {
        params: {
          data_inicio: start.toISOString().slice(0, 10),
          limit: 3000,
        },
      }),
      api.get('/relatorios/mensais').catch(() => ({ data: [] })),
    ]).then(([medidasResponse, relatoriosResponse]) => {
      const medidasData = medidasResponse.data || []
      const relatoriosData = relatoriosResponse.data || []

      setDiario(agruparDiario(medidasData))

      if (relatoriosData.length) {
        const mensalRelatorio = relatoriosData
          .map(item => ({
            mes: new Date(item.mes).toLocaleDateString('pt-BR', { month: 'short', year: '2-digit' }),
            geracao: Number(item.geracao_mensal_realizada || 0),
            potencia: Number(item.geracao_diaria_realizada || 0),
          }))
          .slice(0, 24)
          .reverse()
        setMensal(mensalRelatorio)
      } else {
        setMensal(agruparMensal(medidasData))
      }
    })
  }, [])

  return (
    <div className="min-h-screen bg-gray-50 dark:bg-gray-950 text-gray-900 dark:text-white p-8">
      <div className="max-w-5xl mx-auto space-y-8">

        <div className="flex flex-wrap justify-between items-center gap-3">
          <div>
            <h1 className="text-3xl font-bold">Gráficos</h1>
            <p className="text-gray-500 dark:text-gray-400 text-sm mt-1">Monitoramento de geração e potência</p>
          </div>
          <div className="flex gap-2">
            <ThemeToggle />
            <button onClick={() => navigate('/dashboard')} className="flex items-center gap-2 bg-white dark:bg-gray-900 hover:bg-gray-100 dark:hover:bg-gray-800 border border-gray-200 dark:border-gray-700 text-gray-900 dark:text-white px-4 py-2 rounded-xl text-sm transition">
              ← Voltar
            </button>
          </div>
        </div>

        <ChartCard title="Geração Diária — kWh">
          <ResponsiveContainer width="100%" height={280}>
            <BarChart data={diario} barCategoryGap="30%">
              <CartesianGrid strokeDasharray="3 3" stroke={gridColor} vertical={false} />
              <XAxis dataKey="dia" tick={{ fill: tickColor, fontSize: 11 }} axisLine={false} tickLine={false} interval={4} />
              <YAxis tick={{ fill: tickColor, fontSize: 11 }} axisLine={false} tickLine={false} />
              <Tooltip content={<TooltipCustom cor="#22c55e" dark={dark} />} cursor={false} />
              <Bar dataKey="geracao" name="kWh" radius={[6, 6, 0, 0]} fill="#22c55e" activeBar={{ fill: '#16a34a' }} />
            </BarChart>
          </ResponsiveContainer>
        </ChartCard>

        <ChartCard title="Potência Média Diária — kW">
          <ResponsiveContainer width="100%" height={280}>
            <LineChart data={diario}>
              <CartesianGrid strokeDasharray="3 3" stroke={gridColor} vertical={false} />
              <XAxis dataKey="dia" tick={{ fill: tickColor, fontSize: 11 }} axisLine={false} tickLine={false} interval={4} />
              <YAxis tick={{ fill: tickColor, fontSize: 11 }} axisLine={false} tickLine={false} />
              <Tooltip content={<TooltipCustom cor="#60a5fa" dark={dark} />} cursor={{ stroke: '#1e40af', strokeWidth: 1, strokeDasharray: '4 4' }} />
              <Line type="monotone" dataKey="potencia" name="kW" stroke="#3b82f6" dot={false} strokeWidth={2.5}
                activeDot={{ r: 5, fill: '#60a5fa', stroke: '#1e3a8a', strokeWidth: 2 }} />
            </LineChart>
          </ResponsiveContainer>
        </ChartCard>

        <ChartCard title="Geração Mensal — kWh">
          <ResponsiveContainer width="100%" height={280}>
            <BarChart data={mensal} barCategoryGap="35%">
              <CartesianGrid strokeDasharray="3 3" stroke={gridColor} vertical={false} />
              <XAxis dataKey="mes" tick={{ fill: tickColor, fontSize: 12 }} axisLine={false} tickLine={false} />
              <YAxis tick={{ fill: tickColor, fontSize: 11 }} axisLine={false} tickLine={false} />
              <Tooltip content={<TooltipCustom cor="#fbbf24" dark={dark} />} cursor={false} />
              <Bar dataKey="geracao" name="kWh" radius={[6, 6, 0, 0]} fill="#f59e0b" activeBar={{ fill: '#d97706' }} />
            </BarChart>
          </ResponsiveContainer>
        </ChartCard>

      </div>
    </div>
  )
}
