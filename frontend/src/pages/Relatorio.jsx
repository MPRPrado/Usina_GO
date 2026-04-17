import { useEffect, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import jsPDF from 'jspdf'
import autoTable from 'jspdf-autotable'
import api from '../services/api'

export default function Relatorio() {
  const [inversores, setInversores] = useState([])
  const [medidas, setMedidas] = useState([])
  const [form, setForm] = useState({
    dataInicio: '',
    dataFim: '',
    contaEnergia: '',
    tarifa: '',
  })
  const navigate = useNavigate()

  useEffect(() => {
    api.get('/inversores').then(r => setInversores(r.data))
    api.get('/medidas').then(r => setMedidas(r.data))
  }, [])

  function calcular() {
    const inicio = new Date(form.dataInicio)
    const fim = new Date(form.dataFim)
    fim.setHours(23, 59, 59)

    const filtradas = medidas.filter(m => {
      const d = new Date(m.data)
      return d >= inicio && d <= fim
    })

    const geracaoTotal = filtradas.reduce((s, m) => s + m.geracao_kwh, 0)
    const tarifa = parseFloat(form.tarifa) || 0
    const contaEnergia = parseFloat(form.contaEnergia) || 0
    const economia = geracaoTotal * tarifa
    const percentual = contaEnergia > 0 ? ((economia / contaEnergia) * 100).toFixed(1) : 0

    const porInversor = inversores.map(inv => {
      const g = filtradas.filter(m => m.inversor_id === inv.id).reduce((s, m) => s + m.geracao_kwh, 0)
      return { nome: inv.nome, localizacao: inv.localizacao, geracao: g.toFixed(2) }
    })

    return { geracaoTotal: geracaoTotal.toFixed(2), economia: economia.toFixed(2), percentual, porInversor, totalMedidas: filtradas.length }
  }

  function gerarPDF() {
    const { geracaoTotal, economia, percentual, porInversor, totalMedidas } = calcular()
    const doc = new jsPDF()
    const verde = [34, 197, 94]
    const cinzaEscuro = [17, 24, 39]
    const cinzaMedio = [75, 85, 99]

    // Fundo do cabeçalho
    doc.setFillColor(...cinzaEscuro)
    doc.rect(0, 0, 210, 40, 'F')

    doc.setTextColor(255, 255, 255)
    doc.setFontSize(18)
    doc.setFont('helvetica', 'bold')
    doc.text('Usina Solar Padre Furusawa', 14, 18)

    doc.setFontSize(9)
    doc.setFont('helvetica', 'normal')
    doc.setTextColor(...cinzaMedio)
    doc.text('ANEAS — Companhia de Jesus do Brasil', 14, 26)
    doc.text(`Relatório gerado em ${new Date().toLocaleDateString('pt-BR')}`, 14, 33)

    // Período
    doc.setTextColor(...cinzaEscuro)
    doc.setFontSize(10)
    doc.setFont('helvetica', 'bold')
    doc.text('PERÍODO ANALISADO', 14, 52)
    doc.setFont('helvetica', 'normal')
    doc.setFontSize(9)
    doc.setTextColor(...cinzaMedio)
    doc.text(`${new Date(form.dataInicio).toLocaleDateString('pt-BR')} até ${new Date(form.dataFim).toLocaleDateString('pt-BR')}`, 14, 59)
    doc.text(`${totalMedidas} registros de medição`, 14, 65)

    // Cards de resumo
    const cards = [
      { label: 'Geração Total', valor: `${geracaoTotal} kWh`, cor: verde },
      { label: 'Economia Estimada', valor: `R$ ${economia}`, cor: [59, 130, 246] },
      { label: 'Redução na Conta', valor: `${percentual}%`, cor: [234, 179, 8] },
      { label: 'Conta de Energia', valor: `R$ ${form.contaEnergia}`, cor: cinzaMedio },
    ]

    cards.forEach((card, i) => {
      const x = 14 + (i % 2) * 93
      const y = 75 + Math.floor(i / 2) * 28
      doc.setFillColor(245, 247, 250)
      doc.roundedRect(x, y, 88, 22, 3, 3, 'F')
      doc.setFontSize(7)
      doc.setFont('helvetica', 'normal')
      doc.setTextColor(...cinzaMedio)
      doc.text(card.label.toUpperCase(), x + 5, y + 8)
      doc.setFontSize(13)
      doc.setFont('helvetica', 'bold')
      doc.setTextColor(...card.cor)
      doc.text(card.valor, x + 5, y + 17)
    })

    // Tabela por inversor
    doc.setFontSize(10)
    doc.setFont('helvetica', 'bold')
    doc.setTextColor(...cinzaEscuro)
    doc.text('GERAÇÃO POR INVERSOR', 14, 140)

    autoTable(doc, {
      startY: 145,
      head: [['Inversor', 'Localização', 'Geração (kWh)']],
      body: porInversor.map(inv => [inv.nome, inv.localizacao, inv.geracao]),
      styles: { fontSize: 9, cellPadding: 5 },
      headStyles: { fillColor: cinzaEscuro, textColor: 255, fontStyle: 'bold' },
      alternateRowStyles: { fillColor: [248, 250, 252] },
      columnStyles: { 2: { halign: 'right', textColor: verde } },
    })

    // Informações adicionais
    const finalY = doc.lastAutoTable.finalY + 12
    doc.setFontSize(10)
    doc.setFont('helvetica', 'bold')
    doc.setTextColor(...cinzaEscuro)
    doc.text('IMPACTO AMBIENTAL ESTIMADO', 14, finalY)

    const co2 = (parseFloat(geracaoTotal) * 0.0817).toFixed(1)
    const arvores = Math.round(parseFloat(geracaoTotal) * 0.0817 / 0.116)

    autoTable(doc, {
      startY: finalY + 5,
      body: [
        ['CO2 nao emitido', `${co2} kg`],
        ['Equivalente em árvores plantadas', `${arvores} árvores`],
        ['Tarifa utilizada', `R$ ${form.tarifa}/kWh`],
      ],
      styles: { fontSize: 9, cellPadding: 4 },
      columnStyles: { 1: { halign: 'right', fontStyle: 'bold', textColor: verde } },
      theme: 'plain',
      alternateRowStyles: { fillColor: [248, 250, 252] },
    })

    doc.save(`relatorio-usina-${form.dataInicio}-${form.dataFim}.pdf`)
  }

  const input = "bg-gray-800 border border-gray-700 focus:border-green-500 text-white px-4 py-2.5 rounded-xl outline-none transition w-full text-sm"
  const { geracaoTotal, economia, percentual } = form.dataInicio && form.dataFim ? calcular() : {}

  return (
    <div className="min-h-screen bg-gray-950 text-white p-8">
      <div className="max-w-2xl mx-auto space-y-8">

        <div className="flex justify-between items-center">
          <div>
            <h1 className="text-3xl font-bold text-white">Relatório</h1>
            <p className="text-gray-500 text-sm mt-1">Geração e economia de energia</p>
          </div>
          <button onClick={() => navigate('/dashboard')} className="bg-gray-800 hover:bg-gray-700 border border-gray-700 px-4 py-2 rounded-xl text-sm transition">
            ← Voltar
          </button>
        </div>

        <div className="bg-gray-900 border border-gray-800 rounded-2xl p-6 space-y-4">
          <p className="text-gray-400 text-xs uppercase tracking-widest">Período</p>
          <div className="grid grid-cols-2 gap-4">
            <div className="space-y-1">
              <label className="text-xs text-gray-500">Data Início</label>
              <input type="date" className={input} value={form.dataInicio} onChange={e => setForm({ ...form, dataInicio: e.target.value })} />
            </div>
            <div className="space-y-1">
              <label className="text-xs text-gray-500">Data Fim</label>
              <input type="date" className={input} value={form.dataFim} onChange={e => setForm({ ...form, dataFim: e.target.value })} />
            </div>
          </div>

          <p className="text-gray-400 text-xs uppercase tracking-widest pt-2">Dados Financeiros</p>
          <div className="grid grid-cols-2 gap-4">
            <div className="space-y-1">
              <label className="text-xs text-gray-500">Conta de Energia (R$)</label>
              <input type="number" step="0.01" placeholder="Ex: 1500.00" className={input} value={form.contaEnergia} onChange={e => setForm({ ...form, contaEnergia: e.target.value })} />
            </div>
            <div className="space-y-1">
              <label className="text-xs text-gray-500">Tarifa (R$/kWh)</label>
              <input type="number" step="0.001" placeholder="Ex: 0.85" className={input} value={form.tarifa} onChange={e => setForm({ ...form, tarifa: e.target.value })} />
            </div>
          </div>
        </div>

        {/* Preview */}
        {form.dataInicio && form.dataFim && (
          <div className="grid grid-cols-3 gap-4">
            <div className="bg-green-500/10 border border-green-500/20 rounded-2xl p-5 text-center">
              <p className="text-gray-500 text-xs uppercase tracking-widest mb-1">Geração</p>
              <p className="text-2xl font-bold text-green-400">{geracaoTotal}</p>
              <p className="text-gray-500 text-xs">kWh</p>
            </div>
            <div className="bg-blue-500/10 border border-blue-500/20 rounded-2xl p-5 text-center">
              <p className="text-gray-500 text-xs uppercase tracking-widest mb-1">Economia</p>
              <p className="text-2xl font-bold text-blue-400">R$ {economia}</p>
              <p className="text-gray-500 text-xs">estimado</p>
            </div>
            <div className="bg-yellow-500/10 border border-yellow-500/20 rounded-2xl p-5 text-center">
              <p className="text-gray-500 text-xs uppercase tracking-widest mb-1">Redução</p>
              <p className="text-2xl font-bold text-yellow-400">{percentual}%</p>
              <p className="text-gray-500 text-xs">na conta</p>
            </div>
          </div>
        )}

        <button
          onClick={gerarPDF}
          disabled={!form.dataInicio || !form.dataFim || !form.tarifa}
          className="w-full bg-green-600 hover:bg-green-500 disabled:opacity-40 disabled:cursor-not-allowed text-white py-3 rounded-xl font-semibold text-sm transition"
        >
          ↓ Gerar PDF
        </button>

      </div>
    </div>
  )
}
