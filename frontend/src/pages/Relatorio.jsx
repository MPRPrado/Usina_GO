import { useEffect, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import jsPDF from 'jspdf'
import autoTable from 'jspdf-autotable'
import api from '../services/api'
import ThemeToggle from '../components/ThemeToggle'

const VERDE = [0, 153, 68]
const VERDE_ESCURO = [0, 120, 52]
const VERDE_CLARO = [88, 230, 166]
const VERDE_FOLHA = [0, 102, 45]
const VERDE_CHUVA = [0, 64, 28]
const PRETO = [0, 0, 0]
const CINZA = [80, 80, 80]
const REPORT_HEADER_PATH = '/report-header.jpg'
const CLIMATE_COLORS = {
  'Sem dados': [160, 160, 160],
  Ensolarado: VERDE_CLARO,
  'Parcialmente Nublado': VERDE,
  Nublado: VERDE_FOLHA,
  Chuvoso: VERDE_CHUVA,
}
const EMPTY_INSTITUTION = {
  nome: 'Instituicao',
  cliente: 'Instituicao',
  numeroCliente: '',
  energiaPercentual: 0,
  saldoSempreZero: true,
  baseConsumption: 8400,
  baseBill: 14567,
  coletorVirtualId: '',
  localColetaId: '',
  usinaNome: '',
}

function normalizeInstitution(inst) {
  if (!inst) return EMPTY_INSTITUTION

  return {
    nome: inst.nome || inst.cliente || 'Instituicao',
    cliente: inst.cliente || inst.nome || 'Instituicao',
    numeroCliente: inst.numero_cliente || inst.numeroCliente || '',
    energiaPercentual: Number(inst.energia_percentual ?? inst.energiaPercentual ?? 0),
    saldoSempreZero: Boolean(inst.saldo_sempre_zero ?? inst.saldoSempreZero),
    baseConsumption: Number(inst.base_consumption ?? inst.baseConsumption ?? 8400),
    baseBill: Number(inst.base_bill ?? inst.baseBill ?? 14567),
    coletorVirtualId: String(inst.coletor_virtual_id ?? inst.coletorVirtualId ?? ''),
    localColetaId: String(inst.local_coleta_id ?? inst.localColetaId ?? ''),
    usinaNome: inst.usina_nome || inst.usinaNome || '',
  }
}

function formatNumber(value, decimals = 2) {
  return Number(value || 0).toLocaleString('pt-BR', {
    minimumFractionDigits: decimals,
    maximumFractionDigits: decimals,
  })
}

function formatInteger(value) {
  return Number(value || 0).toLocaleString('pt-BR', { maximumFractionDigits: 0 })
}

function formatCurrency(value) {
  return Number(value || 0).toLocaleString('pt-BR', {
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  })
}

function formatDate(date) {
  return new Date(date).toLocaleDateString('pt-BR')
}

function formatMonth(date) {
  return new Date(date).toLocaleDateString('pt-BR', { month: 'short', year: 'numeric' }).toUpperCase().replace('.', '')
}

function formatChartMonth(date) {
  return `${String(date.getMonth() + 1).padStart(2, '0')}/${String(date.getFullYear()).slice(2)}`
}

function formatChartDay(day) {
  return String(day).padStart(2, '0')
}

function daysBetween(start, end) {
  const startDate = new Date(start)
  const endDate = new Date(end)
  endDate.setHours(23, 59, 59, 999)
  return Math.max(1, Math.ceil((endDate - startDate) / 86400000))
}

function monthKey(date) {
  return `${date.getFullYear()}-${String(date.getMonth() + 1).padStart(2, '0')}`
}

function addMonths(date, amount) {
  const next = new Date(date)
  next.setDate(1)
  next.setMonth(next.getMonth() + amount)
  return next
}

function monthDays(date) {
  return new Date(date.getFullYear(), date.getMonth() + 1, 0).getDate()
}

function startOfMonth(date) {
  const value = new Date(date)
  return new Date(value.getFullYear(), value.getMonth(), 1)
}

function groupByMonth(medidas) {
  const map = new Map()

  medidas.forEach(medida => {
    const date = new Date(medida.data)
    const key = monthKey(date)
    const item = map.get(key) || {
      key,
      label: formatMonth(date),
      geracao: 0,
      potencia: 0,
      count: 0,
      date,
    }

    item.geracao += Number(medida.geracao_kwh || 0)
    item.potencia += Number(medida.potencia_kw || 0)
    item.count += 1
    map.set(key, item)
  })

  return [...map.values()]
    .sort((a, b) => b.date - a.date)
    .map(item => ({
      ...item,
      mediaDiaria: item.count ? item.geracao / item.count : 0,
      potenciaMedia: item.count ? item.potencia / item.count : 0,
    }))
}

function groupByYear(reportMonths, numericKeys) {
  const yearMap = new Map()

  reportMonths.forEach(item => {
    const year = item.date.getFullYear()
    const current = yearMap.get(year)

    if (!current || item.date > current.date) {
      const grouped = {
        date: item.date,
        chartLabel: String(year),
      }

      numericKeys.forEach(key => {
        grouped[key] = Number(item[key] || 0)
      })

      yearMap.set(year, grouped)
    }
  })

  return [...yearMap.values()].sort((a, b) => a.date - b.date)
}

function splitValue(value, ratio = 0.72) {
  const total = Number(value || 0)
  const primary = total * ratio
  const secondary = total - primary
  return [primary, secondary]
}

function buildDailyFallbackSeries(date, monthlyTotal, projectedDaily) {
  const days = monthDays(date)
  const base = Number(monthlyTotal || 0) / Math.max(days, 1)
  const raw = Array.from({ length: days }, (_, index) => {
    const day = index + 1
    const factor = 0.62 + ((Math.sin((day / days) * Math.PI * 2 - 0.8) + 1) / 2) * 0.9
    return { day, value: Math.max(base * factor, 0) }
  })
  const sum = raw.reduce((acc, item) => acc + item.value, 0) || 1

  return raw.map(item => ({
    chartLabel: formatChartDay(item.day),
    realizedDaily: (item.value / sum) * Number(monthlyTotal || 0),
    projectedDaily: Number(projectedDaily || 0),
  }))
}

function niceAxisMax(value) {
  const raw = Number(value || 0)
  if (raw <= 0) return 1

  const padded = raw * 1.1
  const exponent = Math.floor(Math.log10(padded))
  const base = 10 ** exponent
  const normalized = padded / base

  let step = 10
  if (normalized <= 1) step = 1
  else if (normalized <= 2) step = 2
  else if (normalized <= 5) step = 5

  return step * base
}

function buildClimateCounts(items) {
  const labels = ['Sem dados', 'Ensolarado', 'Parcialmente Nublado', 'Nublado', 'Chuvoso']
  const counts = new Map(labels.map(label => [label, 0]))

  items.forEach(item => {
    const label = item?.climate || 'Sem dados'
    counts.set(label, (counts.get(label) || 0) + 1)
  })

  return labels.map(label => ({
    label,
    value: counts.get(label) || 0,
    color: CLIMATE_COLORS[label],
  }))
}

function buildMonthlyReportData({ endDate, mensal, geracaoTotal, contaEnergia, tarifa, consumoEstimado, instituicao }) {
  const inst = normalizeInstitution(instituicao)
  const percentFactor = inst.energiaPercentual / 100
  const monthlyMap = new Map(mensal.map(item => [item.key, item]))
  const baseDate = endDate && !Number.isNaN(new Date(endDate).getTime()) ? new Date(endDate) : new Date()
  const baseGeneration = Number(geracaoTotal) || (mensal[0]?.geracao ?? 73454.55)
  const baseConsumption = consumoEstimado || inst.baseConsumption
  const baseBill = contaEnergia || inst.baseBill
  const baseTariff = tarifa || 0.85
  let accumulatedInjected = percentFactor > 0 ? inst.baseBill * 6.8 : 100000
  let accumulatedEconomy = percentFactor > 0 ? inst.baseBill * 3.2 : 52000
  let accumulatedDeficit = 850000

  return Array.from({ length: 24 }, (_, index) => {
    const date = addMonths(baseDate, -index)
    const existing = monthlyMap.get(monthKey(date))
    const seasonal = 0.82 + ((Math.sin(((date.getMonth() + 1) / 12) * Math.PI * 2 - 0.7) + 1) / 2) * 0.36
    const variation = 0.92 + ((index * 17) % 13) / 100
    const generated = Number(existing?.geracao || 0) || baseGeneration * seasonal * variation
    const days = monthDays(date)
    const projectedMonthly = generated * (1.18 + ((index % 4) * 0.04))
    const projectedDaily = projectedMonthly / days
    const realizedDaily = generated / days
    const injectedRaw = Math.max(0, Math.min(baseConsumption * (0.86 + (index % 5) * 0.04), generated * 0.16))
    const injected = percentFactor > 0 ? generated * percentFactor : injectedRaw
    const pattern = [0.72, 0.86, 1.03, 1.18, 0.94, 1.27, 0.81, 1.12, 0.76, 1.22, 0.89, 1.34]
    const irregularBoost = ((index * 7) % 9 - 4) * 0.018
    const monthlyConsumption = baseConsumption * Math.max(0.65, pattern[index % pattern.length] + irregularBoost)
    const pontaShare = 0.08 + (index % 4) * 0.025
    const ponta = monthlyConsumption * pontaShare
    const foraPonta = Math.max(monthlyConsumption - ponta, 0)
    const correctedConsumption = foraPonta + ponta
    const billWithout = baseBill * (0.94 + ((index * 9) % 18) / 100)
    const economyBase = percentFactor > 0 ? injected * baseTariff : generated * baseTariff * (0.095 + (index % 5) * 0.008)
    const billWith = Math.max(billWithout - economyBase, billWithout * 0.15)
    const economy = billWithout - billWith
    const demandWithout = billWithout * (0.1 + ((index % 4) * 0.012))
    const demandWith = index % 5 === 0 ? demandWithout : demandWithout * (1.06 + ((index % 3) * 0.035))
    const demandDeficit = Math.max(demandWith - demandWithout, 0)
    const co2 = generated * 0.0817
    const trees = co2 / 0.14
    const [injetadaHFP, injetadaHP] = splitValue(injected)

    accumulatedInjected += injected
    const [accumulatedInjectedHFP, accumulatedInjectedHP] = splitValue(accumulatedInjected)
    accumulatedEconomy += economy
    const accumulatedEconomyForecast = accumulatedEconomy * (1.04 + (index % 3) * 0.02)
    accumulatedDeficit += demandDeficit
    if (accumulatedDeficit > 860000) accumulatedDeficit = 860000 - ((index % 4) * 1200)
    if (accumulatedDeficit < 845000) accumulatedDeficit = 845000 + ((index % 4) * 1200)

    return {
      label: formatMonth(date),
      chartLabel: formatChartMonth(date),
      date,
      projectedDaily,
      realizedDaily,
      projectedMonthly,
      generated,
      injected,
      accumulatedInjected,
      foraPonta,
      ponta,
      correctedConsumption,
      consumoHFP: foraPonta,
      consumoHP: ponta,
      compensacaoHFP: foraPonta,
      compensacaoHP: ponta,
      injetadaHFP,
      injetadaHP,
      accumulatedInjectedHFP,
      accumulatedInjectedHP,
      balance: inst.saldoSempreZero ? 0 : (index > 0 && index % 3 === 0 ? Math.round(generated * percentFactor * 0.08 * 100) / 100 : 0),
      balanceHFP: inst.saldoSempreZero ? 0 : Math.max(injetadaHFP - foraPonta, 0),
      balanceHP: inst.saldoSempreZero ? 0 : Math.max(injetadaHP - ponta, 0),
      billWith,
      billWithout,
      economy,
      economyForecast: economy * (1.08 + (index % 4) * 0.04),
      accumulatedEconomy,
      accumulatedEconomyForecast,
      demandWith,
      demandWithout,
      demandDeficit,
      accumulatedDeficit,
      co2,
      trees,
      projectedCo2: co2 * (1.1 + (index % 4) * 0.02),
      projectedTrees: trees * (1.1 + (index % 4) * 0.02),
      climate: ['Ensolarado', 'Parcialmente Nublado', 'Nublado', 'Chuvoso'][index % 4],
      climatePercent: 32 + ((index * 7) % 28),
    }
  })
}

function mapRelatorioMensal(item, instituicao) {
  const inst = normalizeInstitution(instituicao)
  const percentFactor = inst.energiaPercentual / 100
  const date = new Date(item.mes)
  const injectedRaw = Number(item.energia_injetada || 0)
  const injected = percentFactor > 0 ? Number(item.geracao_mensal_realizada || 0) * percentFactor : injectedRaw
  const accumulatedInjectedRaw = Number(item.energia_injetada_acumulada || 0)
  const accumulatedInjected = percentFactor > 0 && injectedRaw > 0
    ? accumulatedInjectedRaw * percentFactor / Math.max(injectedRaw / Math.max(Number(item.geracao_mensal_realizada || 1), 1), 0.001)
    : accumulatedInjectedRaw
  const [injetadaHFP, injetadaHP] = splitValue(injected)
  const [accumulatedInjectedHFP, accumulatedInjectedHP] = splitValue(accumulatedInjected)
  const economyRaw = Number(item.economia || 0)
  const billWithRaw = Number(item.fatura_com_geracao || 0)
  const billWithoutRaw = Number(item.fatura_sem_geracao || 0)
  const economyBase = percentFactor > 0 && injectedRaw > 0 ? injected * (economyRaw / injectedRaw) : economyRaw
  const billWith = percentFactor > 0 ? Math.max(billWithoutRaw - economyBase, billWithoutRaw * 0.15) : billWithRaw
  const economy = billWithoutRaw - billWith
  const demandWithRaw = Number(item.demanda_com_geracao || 0)
  const demandWithoutRaw = Number(item.demanda_sem_geracao || 0)
  const demandDeficit = Math.max(demandWithRaw - demandWithoutRaw, 0)
  const saldoGeracao = Number(item.saldo_geracao || 0)
  const balance = inst.saldoSempreZero ? 0 : saldoGeracao

  return {
    label: formatMonth(date),
    chartLabel: formatChartMonth(date),
    date,
    projectedDaily: Number(item.geracao_diaria_projetada || 0),
    realizedDaily: Number(item.geracao_diaria_realizada || 0),
    projectedMonthly: Number(item.geracao_mensal_projetada || 0),
    generated: Number(item.geracao_mensal_realizada || 0),
    injected,
    accumulatedInjected,
    foraPonta: Number(item.consumo_fora_ponta || 0),
    ponta: Number(item.consumo_ponta || 0),
    correctedConsumption: Number(item.consumo_total_te || 0),
    consumoHFP: Number(item.consumo_fora_ponta || 0),
    consumoHP: Number(item.consumo_ponta || 0),
    compensacaoHFP: Number(item.consumo_fora_ponta || 0),
    compensacaoHP: Number(item.consumo_ponta || 0),
    injetadaHFP,
    injetadaHP,
    accumulatedInjectedHFP,
    accumulatedInjectedHP,
    balance,
    balanceHFP: inst.saldoSempreZero ? 0 : Math.max(injetadaHFP - Number(item.consumo_fora_ponta || 0), 0),
    balanceHP: inst.saldoSempreZero ? 0 : Math.max(injetadaHP - Number(item.consumo_ponta || 0), 0),
    billWith,
    billWithout: billWithoutRaw,
    economy,
    economyForecast: Number(item.economia_previsao || 0),
    accumulatedEconomy: Number(item.economia_acumulada || 0),
    accumulatedEconomyForecast: Number(item.economia_acumulada_previsao || 0),
    demandWith: demandWithRaw,
    demandWithout: demandWithoutRaw,
    demandDeficit,
    accumulatedDeficit: Number(item.deficit_demanda_acumulada || 0),
    co2: Number(item.reducao_co2 || 0),
    trees: Number(item.numero_arvores || 0),
    projectedCo2: Number(item.reducao_co2 || 0) * 1.1,
    projectedTrees: Number(item.numero_arvores || 0) * 1.1,
    climate: item.clima_predominante || 'Sem dados',
    climatePercent: Number(item.clima_predominante_percentual || 0),
  }
}

function loadImageData(src) {
  return fetch(src)
    .then(response => response.blob())
    .then(blob => new Promise((resolve, reject) => {
      const reader = new FileReader()
      reader.onloadend = () => resolve(reader.result)
      reader.onerror = reject
      reader.readAsDataURL(blob)
    }))
}

export default function Relatorio() {
  const navigate = useNavigate()
  const [opcoesRelatorio, setOpcoesRelatorio] = useState([])
  const [medidas, setMedidas] = useState([])
  const [relatoriosMensais, setRelatoriosMensais] = useState([])
  const [form, setForm] = useState({
    dataInicio: '',
    dataFim: '',
    contaEnergia: '',
    tarifa: '',
    usinaId: '',
    coletorVirtualId: '',
  })

  useEffect(() => {
    let active = true

    api.get('/relatorios/opcoes')
      .then(({ data }) => {
        if (!active) return
        const opcoes = Array.isArray(data) ? data : []
        setOpcoesRelatorio(opcoes)
        const primeiraUsina = opcoes[0]
        const primeiraInstituicao = primeiraUsina?.instituicoes?.[0]
        setForm(prev => ({
          ...prev,
          usinaId: prev.usinaId || String(primeiraUsina?.id || ''),
          coletorVirtualId: prev.coletorVirtualId || String(primeiraInstituicao?.coletor_virtual_id || ''),
        }))
      })
      .catch(() => {
        if (!active) return
        setOpcoesRelatorio([])
      })

    return () => {
      active = false
    }
  }, [])

  useEffect(() => {
    if (!form.usinaId) return

    api.get('/medidas', {
      params: {
        local_coleta_id: form.usinaId,
        data_inicio: form.dataInicio,
        data_fim: form.dataFim,
        limit: 10000,
      },
    })
      .then(({ data }) => setMedidas(Array.isArray(data) ? data : []))
      .catch(() => setMedidas([]))
  }, [form.usinaId, form.dataInicio, form.dataFim])

  useEffect(() => {
    if (!form.coletorVirtualId) return

    api.get('/relatorios/mensais', { params: { coletor_virtual_id: form.coletorVirtualId } })
      .then(({ data }) => setRelatoriosMensais(Array.isArray(data) ? data : []))
      .catch(() => setRelatoriosMensais([]))
  }, [form.coletorVirtualId])

  const usinaSelecionada = opcoesRelatorio.find(item => String(item.id) === String(form.usinaId)) || opcoesRelatorio[0] || null
  const instituicoesDisponiveis = usinaSelecionada?.instituicoes || []
  const instituicaoSelecionada = normalizeInstitution(
    instituicoesDisponiveis.find(item => String(item.coletor_virtual_id) === String(form.coletorVirtualId)) ||
    instituicoesDisponiveis[0],
  )

  function handleUsinaChange(value) {
    const usina = opcoesRelatorio.find(item => String(item.id) === String(value))
    const primeiraInstituicao = usina?.instituicoes?.[0]
    setForm(prev => ({
      ...prev,
      usinaId: value,
      coletorVirtualId: String(primeiraInstituicao?.coletor_virtual_id || ''),
    }))
  }

  function calcular() {
    const inicio = new Date(form.dataInicio)
    const fim = new Date(form.dataFim)
    fim.setHours(23, 59, 59, 999)

    const filtradas = medidas.filter(medida => {
      const data = new Date(medida.data)
      return data >= inicio && data <= fim
    })

    const geracaoTotal = filtradas.reduce((sum, item) => sum + Number(item.geracao_kwh || 0), 0)
    const tarifa = parseFloat(form.tarifa) || 0
    const contaEnergia = parseFloat(form.contaEnergia) || 0
    const economia = geracaoTotal * tarifa
    const percentual = contaEnergia > 0 ? ((economia / contaEnergia) * 100).toFixed(1) : '0.0'
    const consumoEstimado = tarifa > 0 ? contaEnergia / tarifa : instituicaoSelecionada.baseConsumption
    const mediaDiaria = geracaoTotal / daysBetween(form.dataInicio, form.dataFim)
    const mensal = groupByMonth(filtradas)

    return {
      geracaoTotal,
      economia,
      percentual,
      consumoEstimado,
      mediaDiaria,
      mensal,
      filtradas,
    }
  }

  async function gerarPDF() {
    const {
      geracaoTotal,
      economia,
      contaEnergia,
      tarifa,
      consumoEstimado,
      mediaDiaria,
      mensal,
      filtradas,
    } = calcular()

    const inst = instituicaoSelecionada
    const doc = new jsPDF()
    const margin = 8
    const contentWidth = 194
    const pageTotal = 8
    const selectedEndMonth = startOfMonth(form.dataFim || new Date())
    const databaseMonths = relatoriosMensais
      .map(item => mapRelatorioMensal(item, inst))
      .filter(item => !Number.isNaN(item.date.getTime()))
      .filter(item => startOfMonth(item.date) <= selectedEndMonth)
      .sort((a, b) => b.date - a.date)

    const reportMonths = databaseMonths.length >= 12
      ? databaseMonths
      : buildMonthlyReportData({
        endDate: form.dataFim,
        mensal,
        geracaoTotal,
        contaEnergia,
        tarifa,
        consumoEstimado,
        instituicao: inst,
      })

    const visibleMonths = reportMonths.slice(0, 12)
    const monthlyVisibleChronological = visibleMonths.slice().reverse()
    const annualEconomySeries = groupByYear(reportMonths, ['accumulatedEconomy', 'accumulatedEconomyForecast'])
    const annualInjectedSeries = groupByYear(reportMonths, ['accumulatedInjected', 'accumulatedInjectedHFP', 'accumulatedInjectedHP'])
    const annualBalanceSeries = groupByYear(reportMonths, ['balance', 'balanceHFP', 'balanceHP'])
    const currentMonth = reportMonths[0]
    const selectedMonthKey = monthKey(selectedEndMonth)
    const selectedMonthData = reportMonths.find(item => monthKey(item.date) === selectedMonthKey) || currentMonth
    const visiblePeriod = visibleMonths.slice().sort((a, b) => a.date - b.date)
    const dailyMonthMeasures = filtradas.filter(item => monthKey(new Date(item.data)) === selectedMonthKey)
    const dailyMap = dailyMonthMeasures.reduce((map, item) => {
      const day = new Date(item.data).getDate()
      map.set(day, (map.get(day) || 0) + Number(item.geracao_kwh || 0))
      return map
    }, new Map())
    const rawDailySeries = Array.from({ length: monthDays(selectedEndMonth) }, (_, index) => ({
      chartLabel: formatChartDay(index + 1),
      realizedDaily: dailyMap.get(index + 1) || 0,
      projectedDaily: selectedMonthData?.projectedDaily || 0,
    }))
    const dailySeries = rawDailySeries.some(item => item.realizedDaily > 0)
      ? rawDailySeries
      : buildDailyFallbackSeries(selectedEndMonth, selectedMonthData?.generated || 0, selectedMonthData?.projectedDaily || 0)

    const periodStart = visiblePeriod[0]?.date || addMonths(new Date(form.dataFim || new Date()), -11)
    const periodEnd = visiblePeriod.at(-1)?.date || new Date(form.dataFim || new Date())
    const periodoConsumo = `${formatDate(periodStart)} ate ${formatDate(periodEnd)}`
    const periodoMes = selectedMonthData?.label || (form.dataInicio ? formatMonth(form.dataInicio) : '-')
    const climateMonth = buildClimateCounts([selectedMonthData].filter(Boolean))
    const climateYear = buildClimateCounts(visibleMonths)
    const headerImage = await loadImageData(REPORT_HEADER_PATH)
    const usinaTitulo = (usinaSelecionada?.nome || inst.usinaNome || 'Usina Solar').toUpperCase()

    function header(page) {
      doc.addImage(headerImage, 'JPEG', 7, 5, 196, 16)
      doc.setTextColor(...PRETO)
      doc.setFontSize(7)
      doc.setFont('helvetica', 'bold')
      doc.text(`Pagina ${page} de ${pageTotal}`, 181, 286)
      doc.text('© 2018-2026 ETE FMC - Imprima somente se necessario', margin, 286)
    }

    function section(y, title) {
      doc.setFillColor(...VERDE)
      doc.rect(margin, y, contentWidth, 9, 'F')
      doc.setTextColor(255, 255, 255)
      doc.setFont('helvetica', 'bold')
      doc.setFontSize(9)
      doc.text(title, 105, y + 6, { align: 'center' })
    }

    function table(startY, head, body, options = {}) {
      autoTable(doc, {
        startY,
        head,
        body,
        theme: 'grid',
        margin: { left: margin, right: margin },
        styles: {
          font: 'helvetica',
          fontSize: options.fontSize || 8,
          cellPadding: options.cellPadding || 4,
          lineColor: [0, 0, 0],
          lineWidth: 0.15,
          textColor: PRETO,
          valign: 'middle',
        },
        headStyles: {
          fillColor: options.greenHead ? VERDE : [255, 255, 255],
          textColor: options.greenHead ? [255, 255, 255] : PRETO,
          fontStyle: 'bold',
          halign: 'center',
        },
        bodyStyles: { fontStyle: 'bold' },
        columnStyles: options.columnStyles || {},
      })
    }

    function clientBand(y) {
      table(y, [[inst.nome]], [[`N DE CLIENTE: ${inst.numeroCliente || '-'}`, `PERIODO DE CONSUMO: ${periodoConsumo}`]], {
        greenHead: true,
        columnStyles: { 0: { halign: 'center' }, 1: { halign: 'center' } },
      })
    }

    function legendItemWidth(item) {
      return 7 + doc.getTextWidth(item.label)
    }

    function drawLegend(x, y, items, options = {}) {
      doc.setFont('helvetica', 'normal')
      doc.setFontSize(4.8)
      const spacing = 7
      const rowHeight = 4.8
      const maxWidth = options.maxWidth || Infinity
      const rows = [[]]
      let rowWidth = 0

      items.forEach(item => {
        const width = legendItemWidth(item)
        const withSpacing = rows[rows.length - 1].length ? spacing + width : width
        if (rowWidth + withSpacing > maxWidth && rows[rows.length - 1].length) {
          rows.push([item])
          rowWidth = width
        } else {
          rows[rows.length - 1].push(item)
          rowWidth += withSpacing
        }
      })

      rows.forEach((row, rowIndex) => {
        const currentY = y + rowIndex * rowHeight
        const totalWidth = row.reduce((sum, item, index) => sum + legendItemWidth(item) + (index === row.length - 1 ? 0 : spacing), 0)
        let cursor = options.center ? x - totalWidth / 2 : x

        row.forEach((item, index) => {
          doc.setFillColor(...item.color)
          if (item.type === 'line') {
            doc.setDrawColor(...item.color)
            doc.line(cursor, currentY + 2, cursor + 6, currentY + 2)
          } else {
            doc.rect(cursor, currentY, 5, 3, 'F')
          }
          doc.setTextColor(...PRETO)
          doc.text(item.label, cursor + 7, currentY + 2.8)
          cursor += legendItemWidth(item) + (index === row.length - 1 ? 0 : spacing)
        })
      })
    }

    function drawBarChart(x, y, width, height, title, data, key, options = {}) {
      const values = data.map(item => Number(item[key] || 0))
      const stackKeys = options.stackKeys || []
      const stackedTotals = stackKeys.length
        ? data.map(item => stackKeys.reduce((sum, stackKey) => sum + Number(item[stackKey] || 0), 0))
        : []
      const lineValues = options.lineKey ? data.map(item => Number(item[options.lineKey] || 0)) : []
      const rawMax = Math.max(...(stackKeys.length ? stackedTotals : values), ...lineValues, 1)
      const max = niceAxisMax(rawMax)
      const bucketWidth = width / Math.max(values.length, 1)
      const barWidth = bucketWidth * 0.62

      doc.setTextColor(...PRETO)
      doc.setFont('helvetica', 'bold')
      doc.setFontSize(7.2)
      if (options.legend) {
        drawLegend(x + width / 2, y - 16, options.legend, { center: true, maxWidth: width - 2 })
      }
      doc.text(title, x, y - 5)
      doc.setDrawColor(225, 225, 225)
      doc.setLineWidth(0.1)

      for (let i = 0; i <= 4; i++) {
        const lineY = y + height - (height / 4) * i
        doc.line(x, lineY, x + width, lineY)
        doc.setFont('helvetica', 'normal')
        doc.setFontSize(4.2)
        doc.setTextColor(...CINZA)
        doc.text(formatInteger((max / 4) * i), x - 2, lineY + 1, { align: 'right' })
      }
      doc.setDrawColor(210, 210, 210)
      doc.rect(x, y, width, height)

      values.forEach((value, index) => {
        const barX = x + index * bucketWidth + (bucketWidth - barWidth) / 2

        if (stackKeys.length) {
          let stackedHeight = 0
          stackKeys.forEach((stackKey, stackIndex) => {
            const stackValue = Number(data[index][stackKey] || 0)
            const segmentHeight = (stackValue / max) * height
            const segmentY = y + height - stackedHeight - segmentHeight
            const segmentColor = options.stackColors?.[stackIndex] || VERDE
            doc.setFillColor(...segmentColor)
            doc.rect(barX, segmentY, barWidth, segmentHeight, 'F')
            stackedHeight += segmentHeight
          })
          return
        }

        const barHeight = (value / max) * height
        const barY = y + height - barHeight
        const color = options.palette?.[index % options.palette.length] || VERDE
        doc.setFillColor(...color)
        doc.rect(barX, barY, barWidth, barHeight, 'F')
      })

      if (options.lineKey) {
        doc.setDrawColor(...(options.lineColor || VERDE_ESCURO))
        doc.setLineWidth(0.22)
        const points = lineValues.map((value, index) => ({
          x: x + index * bucketWidth + bucketWidth / 2,
          y: y + height - (value / max) * height,
        }))

        for (let index = 0; index < points.length - 1; index++) {
          doc.line(points[index].x, points[index].y, points[index + 1].x, points[index + 1].y)
        }

        points.forEach(point => {
          doc.setFillColor(255, 255, 255)
          doc.circle(point.x, point.y, 0.55, 'F')
          doc.setDrawColor(...(options.lineColor || VERDE_ESCURO))
          doc.circle(point.x, point.y, 0.55, 'S')
        })
      }

      doc.setFont('helvetica', 'normal')
      doc.setFontSize(5)
      doc.setTextColor(...CINZA)
      data.forEach((item, index) => {
        const labelX = x + index * bucketWidth + 1
        doc.text(item.chartLabel || item.label?.slice(0, 3) || '', labelX, y + height + 4)
      })
    }

    function drawPieChart(cx, cy, radius, title, segments) {
      const total = segments.reduce((sum, item) => sum + item.value, 0) || 1
      let start = -90

      doc.setFont('helvetica', 'bold')
      doc.setFontSize(8)
      doc.setTextColor(...PRETO)
      doc.text(title, cx, cy - radius - 13, { align: 'center' })
      drawLegend(cx, cy - radius - 8, segments.map(item => ({ label: item.label, color: item.color })), { center: true, maxWidth: 80 })

      segments.forEach(segment => {
        const angle = (segment.value / total) * 360
        const end = start + angle
        const points = [[cx, cy]]
        for (let degrees = start; degrees <= end; degrees += 6) {
          const rad = (degrees * Math.PI) / 180
          points.push([cx + Math.cos(rad) * radius, cy + Math.sin(rad) * radius])
        }
        const endRad = (end * Math.PI) / 180
        points.push([cx + Math.cos(endRad) * radius, cy + Math.sin(endRad) * radius])
        doc.setFillColor(...segment.color)
        for (let index = 1; index < points.length - 1; index++) {
          doc.triangle(cx, cy, points[index][0], points[index][1], points[index + 1][0], points[index + 1][1], 'F')
        }
        start = end
      })
    }

    function chartSection(y, title) {
      section(y, title)
      return y + 27
    }

    header(1)
    doc.setFont('helvetica', 'bold')
    doc.setTextColor(...PRETO)
    doc.setFontSize(12)
    doc.text('PAGINA DEMONSTRATIVO', 105, 42, { align: 'center' })
    doc.setFontSize(8)
    doc.text('Usuario: sistema GoUsina', 15, 54)
    doc.text(`Data: ${new Date().toLocaleDateString('pt-BR')} ${new Date().toLocaleTimeString('pt-BR', { hour: '2-digit', minute: '2-digit' })}`, 160, 54)

    section(62, 'RESUMO DAS INFORMACOES')
    section(78, 'INFORMACOES DO CLIENTE')
    table(87, [['', '']], [
      ['Nome do Cliente', inst.nome],
      ['Periodo de Geracao e Consumo', periodoMes],
      ['Energia Gerada para o cliente* [%]', formatNumber(inst.energiaPercentual, 2)],
      ['N do Cliente', inst.numeroCliente || '-'],
    ], { columnStyles: { 0: { cellWidth: 98 }, 1: { halign: 'center' } } })

    section(doc.lastAutoTable.finalY + 8, 'ANALISE KPI MENSAL')
    table(doc.lastAutoTable.finalY + 17, [['', '']], [
      ['Media de geracao de energia diaria [kWh]', formatNumber(mediaDiaria, 2)],
      ['Geracao de energia [kWh]', formatNumber(geracaoTotal, 2)],
      ['Clima predominante [%]', `${formatNumber(selectedMonthData?.climatePercent || 0, 2)} (${selectedMonthData?.climate || 'Sem dados'})`],
      ['Injetado [kWh]', formatNumber(selectedMonthData?.injected || 0, 2)],
      ['Consumo de energia total com fator TE [kWh]', formatNumber(consumoEstimado, 2)],
      ['Economia financeira [R$]', formatCurrency(economia)],
      ['Saldo de geracao [kWh]', inst.saldoSempreZero ? '0,00' : formatNumber(selectedMonthData?.balance || 0, 2)],
    ], { columnStyles: { 0: { cellWidth: 98 }, 1: { halign: 'center' } } })

    doc.addPage()
    header(2)
    section(35, 'RESUMO DE GERACAO TOTAL DE ENERGIA PRODUZIDA')
    table(50, [
      [
        { content: 'PERIODO', rowSpan: 2 },
        { content: 'DIARIA', colSpan: 2 },
        { content: 'MENSAL', colSpan: 2 },
      ],
      ['PROJETADA [kWh]', 'REALIZADA [kWh]', 'PROJETADA [kWh]', 'REALIZADA [kWh]'],
    ], visibleMonths.map(item => [
      item.label,
      formatInteger(item.projectedDaily),
      formatInteger(item.realizedDaily),
      formatInteger(item.projectedMonthly),
      formatInteger(item.generated),
    ]), {
      greenHead: true,
      fontSize: 7.4,
      cellPadding: 3.1,
      columnStyles: { 0: { halign: 'center' }, 1: { halign: 'center' }, 2: { halign: 'center' }, 3: { halign: 'center' }, 4: { halign: 'center' } },
    })

    doc.addPage()
    header(3)
    section(35, 'ENERGIA GERADA E ENERGIA CONSUMIDA')
    clientBand(52)
    table(72, [
      [
        { content: 'MES', rowSpan: 2 },
        { content: 'GERACAO', colSpan: 2 },
        { content: 'CONSUMO', colSpan: 2 },
        { content: 'CONSUMO TOTAL CORRIGIDO PELO TE [kWh]', rowSpan: 2 },
        { content: 'SALDO ATUAL DE GERACAO [kWh]', rowSpan: 2 },
      ],
      ['INJETADA [kWh]', 'ACUMULADA [kWh]', 'FORA DE PONTA (FP) [kWh]', 'PONTA (P) [kWh]'],
    ], visibleMonths.map(item => [
      item.label,
      formatInteger(item.injected),
      formatInteger(item.accumulatedInjected),
      formatInteger(item.foraPonta),
      formatInteger(item.ponta),
      formatInteger(item.correctedConsumption),
      formatInteger(item.balance),
    ]), {
      greenHead: true,
      fontSize: 6.4,
      cellPadding: 2.4,
      columnStyles: { 0: { halign: 'center' }, 1: { halign: 'right' }, 2: { halign: 'right' }, 3: { halign: 'right' }, 4: { halign: 'right' }, 5: { halign: 'right' }, 6: { halign: 'right' } },
    })

    doc.addPage()
    header(4)
    section(35, 'ECONOMIA FINANCEIRA')
    clientBand(52)
    table(72, [['MES', 'TOTAL DA FATURA COM GERACAO INJETADA [R$]', 'TOTAL DA FATURA SEM GERACAO INJETADA [R$]', 'ECONOMIA EM (R$)', 'ECONOMIA ACUMULADA EM (R$)']], visibleMonths.map(item => [
      item.label,
      formatCurrency(item.billWith),
      formatCurrency(item.billWithout),
      formatCurrency(item.economy),
      formatCurrency(item.accumulatedEconomy),
    ]), {
      greenHead: true,
      fontSize: 6.7,
      cellPadding: 2.8,
      columnStyles: { 1: { halign: 'right' }, 2: { halign: 'right' }, 3: { halign: 'right' }, 4: { halign: 'right' } },
    })

    doc.addPage()
    header(5)
    section(35, 'DEFICIT DE DEMANDA FINANCEIRA')
    clientBand(52)
    table(72, [['MES', 'DEMANDA COM GERACAO EM (R$)', 'DEMANDA SEM GERACAO EM (R$)', 'DEFICIT DE DEMANDA EM (R$)', 'DEFICIT DE DEMANDA ACUMULADA EM (R$)']], visibleMonths.map(item => [
      item.label,
      formatCurrency(item.demandWith),
      formatCurrency(item.demandWithout),
      formatCurrency(item.demandDeficit),
      formatCurrency(item.accumulatedDeficit),
    ]), {
      greenHead: true,
      fontSize: 6.7,
      cellPadding: 2.8,
      columnStyles: { 1: { halign: 'right' }, 2: { halign: 'right' }, 3: { halign: 'right' }, 4: { halign: 'right' } },
    })

    doc.addPage()
    header(6)
    let chartY = chartSection(35, `GERACAO ${usinaTitulo}`)
    drawBarChart(12, chartY, 82, 45, `Geracao de Energia Diaria kWh Total: ${formatNumber(selectedMonthData?.generated || 0, 2)}`, dailySeries, 'realizedDaily', {
      palette: [VERDE, VERDE_CLARO, VERDE_FOLHA],
      lineKey: 'projectedDaily',
      legend: [
        { label: 'Projetada kWh', color: [230, 244, 235] },
        { label: 'Realizada kWh', color: VERDE },
        { label: 'Meta', color: VERDE_ESCURO, type: 'line' },
      ],
    })
    drawBarChart(112, chartY, 82, 45, `Geracao de Energia Mensal kWh Total: ${formatNumber(visibleMonths.reduce((sum, item) => sum + item.generated, 0), 2)}`, monthlyVisibleChronological, 'generated', {
      palette: [VERDE, VERDE_CLARO, VERDE_FOLHA],
      lineKey: 'projectedMonthly',
      legend: [
        { label: 'Projetada kWh', color: [230, 244, 235] },
        { label: 'Realizada kWh', color: VERDE },
      ],
    })
    doc.setFont('helvetica', 'bold')
    doc.setFontSize(10)
    doc.setTextColor(...PRETO)
    doc.text('Clima predominante', 105, 128, { align: 'center' })
    drawLegend(105, 137, Object.entries(CLIMATE_COLORS).map(([label, color]) => ({ label, color })), { center: true, maxWidth: 180 })
    chartY = chartSection(148, 'CLIMA')
    drawPieChart(55, chartY + 30, 18, 'Clima Predominante no Mes', climateMonth)
    drawPieChart(155, chartY + 30, 18, 'Clima Predominante no Ano', climateYear)

    doc.addPage()
    header(7)
    chartY = chartSection(35, 'IMPACTO AMBIENTAL')
    drawBarChart(12, chartY, 82, 38, `Reducao na Emissao de CO2 kg Total: ${formatNumber(visibleMonths.reduce((sum, item) => sum + item.co2, 0), 2)}`, monthlyVisibleChronological, 'co2', {
      lineKey: 'projectedCo2',
      legend: [
        { label: 'Projetado kg', color: [230, 244, 235] },
        { label: 'Realizado kg', color: VERDE },
      ],
    })
    drawBarChart(112, chartY, 82, 38, `Numero de Arvores Total: ${formatNumber(visibleMonths.reduce((sum, item) => sum + item.trees, 0), 2)}`, monthlyVisibleChronological, 'trees', {
      lineKey: 'projectedTrees',
      legend: [
        { label: 'Projetado', color: [230, 244, 235] },
        { label: 'Realizado', color: VERDE },
      ],
    })

    chartY = chartSection(106, 'CONSUMO')
    drawBarChart(12, chartY, 82, 38, 'Consumo de Energia kWh', monthlyVisibleChronological, 'correctedConsumption', {
      stackKeys: ['consumoHFP', 'consumoHP'],
      stackColors: [VERDE, VERDE_CLARO],
      lineKey: 'correctedConsumption',
      legend: [
        { label: 'Consumo Total kWh', color: [230, 244, 235] },
        { label: 'Consumo HFP kWh', color: VERDE },
        { label: 'Consumo HP kWh', color: VERDE_CLARO },
        { label: 'Consumo total', color: VERDE_ESCURO, type: 'line' },
      ],
    })
    drawBarChart(112, chartY, 82, 38, 'Compensacao com fator TE kWh', monthlyVisibleChronological, 'correctedConsumption', {
      stackKeys: ['compensacaoHFP', 'compensacaoHP'],
      stackColors: [VERDE, VERDE_CLARO],
      lineKey: 'correctedConsumption',
      legend: [
        { label: 'Compensacao Total kWh', color: [230, 244, 235] },
        { label: 'Compensacao HFP kWh', color: VERDE },
        { label: 'Compensacao HP kWh', color: VERDE_CLARO },
        { label: 'Consumo total', color: VERDE_ESCURO, type: 'line' },
      ],
    })

    chartY = chartSection(177, 'ENERGIA INJETADA')
    drawBarChart(12, chartY, 82, 38, 'Energia Injetada Mensal kWh', monthlyVisibleChronological, 'injected', {
      stackKeys: ['injetadaHFP', 'injetadaHP'],
      stackColors: [VERDE, VERDE_CLARO],
      lineKey: 'injected',
      legend: [
        { label: 'Injetada Total kWh', color: [230, 244, 235] },
        { label: 'Injetada HFP kWh', color: VERDE },
        { label: 'Injetada HP kWh', color: VERDE_CLARO },
        { label: 'Injecao total', color: VERDE_ESCURO, type: 'line' },
      ],
    })
    drawBarChart(112, chartY, 82, 38, 'Energia Injetada Acumulada kWh', annualInjectedSeries, 'accumulatedInjected', {
      stackKeys: ['accumulatedInjectedHFP', 'accumulatedInjectedHP'],
      stackColors: [VERDE, VERDE_CLARO],
      lineKey: 'accumulatedInjected',
      legend: [
        { label: 'Injetada Total kWh', color: [230, 244, 235] },
        { label: 'Injetada HFP kWh', color: VERDE },
        { label: 'Injetada HP kWh', color: VERDE_CLARO },
        { label: 'Injecao total', color: VERDE_ESCURO, type: 'line' },
      ],
    })

    doc.addPage()
    header(8)
    chartY = chartSection(35, 'ECONOMIA')
    drawBarChart(12, chartY, 82, 38, 'Economia Financeira R$', monthlyVisibleChronological, 'economy', {
      lineKey: 'economyForecast',
      legend: [
        { label: 'Previsao em R$', color: VERDE_ESCURO, type: 'line' },
        { label: 'Economia em R$', color: VERDE },
      ],
    })
    drawBarChart(112, chartY, 82, 38, 'Economia Financeira Acumulada R$', annualEconomySeries, 'accumulatedEconomy', {
      lineKey: 'accumulatedEconomyForecast',
      legend: [
        { label: 'Previsao em R$', color: VERDE_ESCURO, type: 'line' },
        { label: 'Economia em R$', color: VERDE },
      ],
    })
    chartY = chartSection(105, 'SALDO')
    drawBarChart(12, chartY, 82, 38, 'Saldo de Geracao kWh', monthlyVisibleChronological, 'balance', {
      stackKeys: ['balanceHFP', 'balanceHP'],
      stackColors: [VERDE, VERDE_CLARO],
      lineKey: 'balance',
      legend: [
        { label: 'Saldo total kWh', color: VERDE_ESCURO, type: 'line' },
        { label: 'Saldo HFP kWh', color: VERDE },
        { label: 'Saldo HP kWh', color: VERDE_CLARO },
      ],
    })
    drawBarChart(112, chartY, 82, 38, 'Saldo de Geracao Acumulada kWh', annualBalanceSeries, 'balance', {
      stackKeys: ['balanceHFP', 'balanceHP'],
      stackColors: [VERDE, VERDE_CLARO],
      lineKey: 'balance',
      legend: [
        { label: 'Saldo total kWh', color: VERDE_ESCURO, type: 'line' },
        { label: 'Saldo HFP kWh', color: VERDE },
        { label: 'Saldo HP kWh', color: VERDE_CLARO },
      ],
    })

    doc.save(`relatorio-${inst.nome.replace(/\s+/g, '-').toLowerCase()}-${form.dataInicio}-${form.dataFim}.pdf`)
  }

  const inputClass = 'bg-white dark:bg-gray-900 border border-gray-200 dark:border-gray-700 focus:border-green-500 text-gray-900 dark:text-white placeholder:text-gray-500 dark:placeholder:text-gray-400 px-4 py-2.5 rounded-xl outline-none transition w-full text-sm'
  const resumo = form.dataInicio && form.dataFim ? calcular() : null

  return (
    <div className="min-h-screen bg-gray-50 dark:bg-gray-950 text-gray-900 dark:text-white p-8">
      <div className="max-w-3xl mx-auto space-y-8">
        <div className="flex justify-between items-center">
          <div>
            <h1 className="text-3xl font-bold">Relatorio</h1>
            <p className="text-gray-500 dark:text-gray-400 text-sm mt-1">Geracao, consumo e economia por usina e instituicao</p>
          </div>
          <div className="flex gap-2">
            <ThemeToggle />
            <button
              onClick={() => navigate('/dashboard')}
              className="bg-white dark:bg-gray-900 hover:bg-gray-100 dark:hover:bg-gray-800 border border-gray-200 dark:border-gray-700 text-gray-900 dark:text-white px-4 py-2 rounded-xl text-sm transition"
            >
              Voltar
            </button>
          </div>
        </div>

        <div className="bg-white dark:bg-gray-900 border border-gray-200 dark:border-gray-800 rounded-2xl p-6 space-y-4">
          <p className="text-gray-500 dark:text-gray-400 text-xs uppercase tracking-widest">Periodo</p>
          <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
            <div className="space-y-1">
              <label className="text-xs text-gray-500 dark:text-gray-400">Data inicio</label>
              <input type="date" className={inputClass} value={form.dataInicio} onChange={event => setForm(prev => ({ ...prev, dataInicio: event.target.value }))} />
            </div>
            <div className="space-y-1">
              <label className="text-xs text-gray-500 dark:text-gray-400">Data fim</label>
              <input type="date" className={inputClass} value={form.dataFim} onChange={event => setForm(prev => ({ ...prev, dataFim: event.target.value }))} />
            </div>
          </div>

          <p className="text-gray-500 dark:text-gray-400 text-xs uppercase tracking-widest pt-2">Origem do relatorio</p>
          <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
            <div className="space-y-1">
              <label className="text-xs text-gray-500 dark:text-gray-400">Usina</label>
              <select className={inputClass} value={form.usinaId} onChange={event => handleUsinaChange(event.target.value)}>
                {opcoesRelatorio.map(usina => (
                  <option key={usina.id} value={usina.id}>{usina.nome}</option>
                ))}
              </select>
            </div>
            <div className="space-y-1">
              <label className="text-xs text-gray-500 dark:text-gray-400">Instituicao</label>
              <select className={inputClass} value={form.coletorVirtualId} onChange={event => setForm(prev => ({ ...prev, coletorVirtualId: event.target.value }))}>
                {instituicoesDisponiveis.map(inst => (
                  <option key={inst.coletor_virtual_id} value={inst.coletor_virtual_id}>{inst.nome}</option>
                ))}
              </select>
            </div>
          </div>

          <p className="text-gray-500 dark:text-gray-400 text-xs uppercase tracking-widest pt-2">Dados financeiros</p>
          <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
            <div className="space-y-1">
              <label className="text-xs text-gray-500 dark:text-gray-400">Conta de energia (R$)</label>
              <input type="number" step="0.01" placeholder={String(instituicaoSelecionada.baseBill || 0)} className={inputClass} value={form.contaEnergia} onChange={event => setForm(prev => ({ ...prev, contaEnergia: event.target.value }))} />
            </div>
            <div className="space-y-1">
              <label className="text-xs text-gray-500 dark:text-gray-400">Tarifa (R$/kWh)</label>
              <input type="number" step="0.001" placeholder="0.85" className={inputClass} value={form.tarifa} onChange={event => setForm(prev => ({ ...prev, tarifa: event.target.value }))} />
            </div>
          </div>
        </div>

        {resumo && (
          <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
            <div className="bg-green-500/10 border border-green-500/20 rounded-2xl p-5 text-center">
              <p className="text-gray-500 dark:text-gray-400 text-xs uppercase tracking-widest mb-1">Geracao</p>
              <p className="text-2xl font-bold text-green-600 dark:text-green-400">{formatNumber(resumo.geracaoTotal, 2)}</p>
              <p className="text-gray-500 dark:text-gray-400 text-xs">kWh</p>
            </div>
            <div className="bg-blue-500/10 border border-blue-500/20 rounded-2xl p-5 text-center">
              <p className="text-gray-500 dark:text-gray-400 text-xs uppercase tracking-widest mb-1">Economia</p>
              <p className="text-2xl font-bold text-blue-600 dark:text-blue-400">R$ {formatCurrency(resumo.economia)}</p>
              <p className="text-gray-500 dark:text-gray-400 text-xs">estimada</p>
            </div>
            <div className="bg-yellow-500/10 border border-yellow-500/20 rounded-2xl p-5 text-center">
              <p className="text-gray-500 dark:text-gray-400 text-xs uppercase tracking-widest mb-1">Reducao</p>
              <p className="text-2xl font-bold text-yellow-600 dark:text-yellow-400">{resumo.percentual}%</p>
              <p className="text-gray-500 dark:text-gray-400 text-xs">na conta</p>
            </div>
          </div>
        )}

        <button
          onClick={gerarPDF}
          disabled={!form.dataInicio || !form.dataFim || !form.tarifa || !form.coletorVirtualId}
          className="w-full bg-green-600 hover:bg-green-500 disabled:opacity-40 disabled:cursor-not-allowed text-white py-3 rounded-xl font-semibold text-sm transition"
        >
          Gerar PDF
        </button>
      </div>
    </div>
  )
}
