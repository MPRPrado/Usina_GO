import { useEffect, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import api from '../services/api'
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

const TooltipCustom = ({ active, payload, label, cor }) => {
  if (!active || !payload?.length) return null
  return (
    <div style={{ backgroundColor: '#0f172a', border: '1px solid #1e293b', borderRadius: 10, padding: '10px 16px' }}>
      <p style={{ color: '#94a3b8', fontSize: 12, marginBottom: 4 }}>{label}</p>
      <p style={{ color: cor, fontWeight: 700, fontSize: 15 }}>{payload[0].value} <span style={{ fontWeight: 400, fontSize: 12 }}>{payload[0].name}</span></p>
    </div>
  )
}

function ChartCard({ title, children }) {
  return (
    <section>
      <h2 className="text-base font-semibold text-gray-400 uppercase tracking-widest mb-3">{title}</h2>
      <div className="bg-gray-900 border border-gray-800 rounded-2xl p-5 shadow-lg" onMouseDown={e => e.preventDefault()}>
        {children}
      </div>
    </section>
  )
}

export default function Graficos() {
  const [diario, setDiario] = useState([])
  const [mensal, setMensal] = useState([])
  const navigate = useNavigate()

  useEffect(() => {
    api.get('/medidas').then(r => {
      setDiario(agruparDiario(r.data))
      setMensal(agruparMensal(r.data))
    })
  }, [])

  return (
    <div className="min-h-screen bg-gray-950 text-white p-8">
      <div className="max-w-5xl mx-auto space-y-8">

        <div className="flex justify-between items-center">
          <div>
            <h1 className="text-3xl font-bold text-white">Gráficos</h1>
            <p className="text-gray-500 text-sm mt-1">Monitoramento de geração e potência</p>
          </div>
          <button onClick={() => navigate('/dashboard')} className="flex items-center gap-2 bg-gray-800 hover:bg-gray-700 border border-gray-700 px-4 py-2 rounded-xl text-sm transition">
            ← Voltar
          </button>
        </div>

        <ChartCard title="Geração Diária — kWh">
          <ResponsiveContainer width="100%" height={280}>
            <BarChart data={diario} barCategoryGap="30%">
              <CartesianGrid strokeDasharray="3 3" stroke="#1e293b" vertical={false} />
              <XAxis dataKey="dia" tick={{ fill: '#475569', fontSize: 11 }} axisLine={false} tickLine={false} interval={4} />
              <YAxis tick={{ fill: '#475569', fontSize: 11 }} axisLine={false} tickLine={false} />
              <Tooltip content={<TooltipCustom cor="#22c55e" />} cursor={false} />
              <Bar dataKey="geracao" name="kWh" radius={[6, 6, 0, 0]} fill="#22c55e" activeBar={{ fill: '#16a34a' }}>
              </Bar>
            </BarChart>
          </ResponsiveContainer>
        </ChartCard>

        <ChartCard title="Potência Média Diária — kW">
          <ResponsiveContainer width="100%" height={280}>
            <LineChart data={diario}>
              <CartesianGrid strokeDasharray="3 3" stroke="#1e293b" vertical={false} />
              <XAxis dataKey="dia" tick={{ fill: '#475569', fontSize: 11 }} axisLine={false} tickLine={false} interval={4} />
              <YAxis tick={{ fill: '#475569', fontSize: 11 }} axisLine={false} tickLine={false} />
              <Tooltip content={<TooltipCustom cor="#60a5fa" />} cursor={{ stroke: '#1e40af', strokeWidth: 1, strokeDasharray: '4 4' }} />
              <Line type="monotone" dataKey="potencia" name="kW" stroke="#3b82f6" dot={false} strokeWidth={2.5}
                activeDot={{ r: 5, fill: '#60a5fa', stroke: '#1e3a8a', strokeWidth: 2 }} />
            </LineChart>
          </ResponsiveContainer>
        </ChartCard>

        <ChartCard title="Geração Mensal — kWh">
          <ResponsiveContainer width="100%" height={280}>
            <BarChart data={mensal} barCategoryGap="35%">
              <CartesianGrid strokeDasharray="3 3" stroke="#1e293b" vertical={false} />
              <XAxis dataKey="mes" tick={{ fill: '#475569', fontSize: 12 }} axisLine={false} tickLine={false} />
              <YAxis tick={{ fill: '#475569', fontSize: 11 }} axisLine={false} tickLine={false} />
              <Tooltip content={<TooltipCustom cor="#fbbf24" />} cursor={false} />
              <Bar dataKey="geracao" name="kWh" radius={[6, 6, 0, 0]} fill="#f59e0b" activeBar={{ fill: '#d97706' }}>
              </Bar>
            </BarChart>
          </ResponsiveContainer>
        </ChartCard>

      </div>
    </div>
  )
}
