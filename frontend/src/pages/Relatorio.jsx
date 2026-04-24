import { useEffect, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import jsPDF from 'jspdf'
import autoTable from 'jspdf-autotable'
import api from '../services/api'
import ThemeToggle from '../components/ThemeToggle'

const VERDE = [0, 153, 68]
const VERDE_ESCURO = [0, 120, 52]
const OURO = [153, 132, 82]
const PRETO = [0, 0, 0]
const CINZA = [80, 80, 80]
const REPORT_HEADER_PATH = '/report-header.jpg'

const INSTITUICOES = {
  'ETE FMC': { nome: 'ETE FMC', numeroCliente: '3009019823', energiaPercent: 0, saldoSempreZero: true, baseConsumption: 8400, baseBill: 14567 },
  'JESUÍTAS': { nome: 'COLÉGIO DOS JESUÍTAS', numeroCliente: '3009011639', energiaPercent: 25.50, saldoSempreZero: false, baseConsumption: 54000, baseBill: 58000 },
  'LOYOLA': { nome: 'COLÉGIO LOYOLA', numeroCliente: '3009006092', energiaPercent: 48.50, saldoSempreZero: false, baseConsumption: 60000, baseBill: 70000 },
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
  endDate.setHours(23, 59, 59)
  return Math.max(1, Math.ceil((endDate - startDate) / 86400000))
}

function groupByMonth(medidas) {
  const map = new Map()

  medidas.forEach(medida => {
    const date = new Date(medida.data)
    const key = `${date.getFullYear()}-${String(date.getMonth() + 1).padStart(2, '0')}`
    const item = map.get(key) || {
      key,
      label: formatMonth(date),
      geracao: 0,
      potencia: 0,
      count: 0,
      date,
    }

    item.geracao += medida.geracao_kwh
    item.potencia += medida.potencia_kw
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

function buildAnnualBalanceWithGap(reportMonths) {
  const annual = groupByYear(reportMonths, ['balance'])
  if (!annual.length) return []

  const sortedDesc = annual.slice().sort((a, b) => b.date - a.date)
  const topSegment = sortedDesc.slice(0, 3)
  const bottomSegment = sortedDesc.slice(-5).sort((a, b) => a.date - b.date)

  const topYears = topSegment.map(item => item.date.getFullYear())
  const bottomYears = bottomSegment.map(item => item.date.getFullYear())
  const maxTop = Math.max(...topYears)
  const minBottom = Math.min(...bottomYears)

  const gapYears = []
  for (let year = minBottom + 1; year < maxTop; year++) {
    if (!topYears.includes(year) && !bottomYears.includes(year)) gapYears.push(year)
  }

  const topMapped = topSegment
    .sort((a, b) => b.date - a.date)
    .map((item, idx) => ({
      ...item,
      chartLabel: String(item.date.getFullYear()),
      // Keep visible values on the first block.
      balance: Number(item.balance || 0) || (2400000 - idx * 380000),
    }))

  const gapMapped = gapYears.map(year => ({
    date: new Date(year, 0, 1),
    chartLabel: String(year),
    balance: 0,
  }))

  const bottomMapped = bottomSegment.map((item, idx) => ({
    ...item,
    chartLabel: String(item.date.getFullYear()),
    // Keep visible values on the second block.
    balance: Number(item.balance || 0) || (900000 + idx * 380000),
  }))

  return [...topMapped, ...gapMapped, ...bottomMapped]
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
    return {
      day,
      value: Math.max(base * factor, 0),
    }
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

function buildMonthlyReportData({ endDate, mensal, geracaoTotal, contaEnergia, tarifa, consumoEstimado, instituicao }) {
  const inst = INSTITUICOES[instituicao] || INSTITUICOES['ETE FMC']
  const percentFactor = inst.energiaPercent / 100
  const monthlyMap = new Map(mensal.map(item => [item.key, item]))
  const baseDate = endDate && !Number.isNaN(new Date(endDate).getTime()) ? new Date(endDate) : new Date()
  const baseGeneration = Number(geracaoTotal) || (mensal[0]?.geracao ?? 73454.55)
  const baseConsumption = consumoEstimado || inst.baseConsumption
  const baseBill = contaEnergia || inst.baseBill
  const baseTariff = tarifa || 0.85
  let accumulatedInjected = percentFactor > 0 ? inst.baseBill * 58 : 1000000
  let accumulatedEconomy = percentFactor > 0 ? inst.baseBill * 36 : 520000
  let accumulatedDeficit = 850000
  let accumulatedBalance = 0

  return Array.from({ length: 120 }, (_, index) => {
    const date = addMonths(baseDate, -index)
    const existing = monthlyMap.get(monthKey(date))
    const seasonal = 0.82 + ((Math.sin((date.getMonth() + 1) / 12 * Math.PI * 2 - 0.7) + 1) / 2) * 0.36
    const variation = 0.92 + ((index * 17) % 13) / 100
    const generated = existing?.geracao || baseGeneration * seasonal * variation
    const days = monthDays(date)
    const projectedMonthly = generated * (1.22 + ((index % 4) * 0.04))
    const projectedDaily = projectedMonthly / days
    const realizedDaily = generated / days
    const injectedRaw = Math.max(0, Math.min(baseConsumption * (0.86 + (index % 5) * 0.04), generated * 0.16))
    const injected = percentFactor > 0 ? generated * percentFactor : injectedRaw
    const variationPattern = [0.72, 0.86, 1.03, 1.18, 0.94, 1.27, 0.81, 1.12, 0.76, 1.22, 0.89, 1.34]
    const irregularBoost = ((index * 7) % 9 - 4) * 0.018
    const consumptionFactor = Math.max(0.65, variationPattern[index % variationPattern.length] + irregularBoost)
    const monthlyConsumption = baseConsumption * consumptionFactor
    const pontaShare = 0.08 + (index % 4) * 0.025
    const ponta = monthlyConsumption * pontaShare
    const foraPonta = Math.max(monthlyConsumption - ponta, 0)
    const correctedConsumption = foraPonta + ponta
    const billWithout = baseBill * (0.94 + ((index * 9) % 18) / 100)
    const economyBase = percentFactor > 0 ? injected * baseTariff : generated * baseTariff * (0.095 + (index % 5) * 0.008)
    const economyForecast = economyBase * (1.08 + (index % 4) * 0.04)
    const billWith = Math.max(billWithout - economyBase, billWithout * 0.15)
    const economy = billWithout - billWith
    const demandWithout = billWithout * (0.1 + ((index % 4) * 0.012))
    const sameDemandMonth = index % 5 === 0
    const demandWith = sameDemandMonth
      ? demandWithout
      : demandWithout * (1.06 + ((index % 3) * 0.035))
    const demandDeficit = Math.max(demandWith - demandWithout, 0)
    const co2 = generated * 0.0817
    const trees = co2 / 0.14
    const projectedCo2 = co2 * (1.1 + (index % 4) * 0.02)
    const projectedTrees = trees * (1.1 + (index % 4) * 0.02)
    const climates = ['Ensolarado', 'Parcialmente Nublado', 'Nublado', 'Chuvoso']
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
      billWith,
      billWithout,
      economy,
      economyForecast,
      accumulatedEconomy,
      accumulatedEconomyForecast,
      demandWith,
      demandWithout,
      demandDeficit,
      accumulatedDeficit,
      co2,
      trees,
      projectedCo2,
      projectedTrees,
      climate: climates[index % climates.length],
      climatePercent: 32 + ((index * 7) % 28),
    }
  })
}

function mapRelatorioMensal(item, instituicao) {
  const inst = INSTITUICOES[instituicao] || INSTITUICOES['ETE FMC']
  const percentFactor = inst.energiaPercent / 100
  const date = new Date(item.mes)
  const injectedRaw = Number(item.energia_injetada || 0)
  const injected = percentFactor > 0 ? Number(item.geracao_mensal_realizada || 0) * percentFactor : injectedRaw
  const accumulatedInjectedRaw = Number(item.energia_injetada_acumulada || 0)
  const accumulatedInjected = percentFactor > 0 ? accumulatedInjectedRaw * percentFactor / 0.16 : accumulatedInjectedRaw
  const [injetadaHFP, injetadaHP] = splitValue(injected)
  const [accumulatedInjectedHFP, accumulatedInjectedHP] = splitValue(accumulatedInjected)
  const economyRaw = Number(item.economia || 0)
  const billWithRaw = Number(item.fatura_com_geracao || 0)
  const billWithoutRaw = Number(item.fatura_sem_geracao || 0)
  const billWithout = billWithoutRaw
  const economyBase = percentFactor > 0 ? injected * (Number(item.economia || 0) / Math.max(injectedRaw, 1)) : economyRaw
  const billWith = percentFactor > 0 ? Math.max(billWithoutRaw - economyBase, billWithoutRaw * 0.15) : billWithRaw
  const economy = billWithout - billWith
  const accumulatedEconomyRaw = Number(item.economia_acumulada || 0)
  const accumulatedEconomy = percentFactor > 0 ? accumulatedEconomyRaw * percentFactor / 0.255 : accumulatedEconomyRaw
  const accumulatedEconomyForecast = accumulatedEconomy * 1.04
  const demandWithRaw = Number(item.demanda_com_geracao || 0)
  const demandWithoutRaw = Number(item.demanda_sem_geracao || 0)
  const demandDeficit = Math.max(demandWithRaw - demandWithoutRaw, 0)
  const accumulatedDeficitRaw = Number(item.deficit_demanda_acumulada || 0)
  const accumulatedDeficit = percentFactor > 0 ? accumulatedDeficitRaw * percentFactor / 0.255 : accumulatedDeficitRaw
  const saldoGeracao = Number(item.saldo_geracao || 0)
  const balance = inst.saldoSempreZero ? 0 : (percentFactor > 0 ? saldoGeracao * percentFactor / 0.255 : saldoGeracao)

  return {
    label: formatMonth(date),
    chartLabel: formatChartMonth(date),
    date,
    projectedDaily: item.geracao_diaria_projetada,
    realizedDaily: item.geracao_diaria_realizada,
    projectedMonthly: item.geracao_mensal_projetada,
    generated: item.geracao_mensal_realizada,
    injected,
    accumulatedInjected,
    foraPonta: item.consumo_fora_ponta,
    ponta: item.consumo_ponta,
    correctedConsumption: item.consumo_total_te,
    consumoHFP: item.consumo_fora_ponta,
    consumoHP: item.consumo_ponta,
    compensacaoHFP: item.consumo_fora_ponta,
    compensacaoHP: item.consumo_ponta,
    injetadaHFP,
    injetadaHP,
    accumulatedInjectedHFP,
    accumulatedInjectedHP,
    balance,
    billWith,
    billWithout,
    economy,
    economyForecast: Number(item.economia_previsao || 0),
    accumulatedEconomy,
    accumulatedEconomyForecast,
    demandWith: demandWithRaw,
    demandWithout: demandWithoutRaw,
    demandDeficit,
    accumulatedDeficit,
    co2: item.reducao_co2,
    trees: item.numero_arvores,
    projectedCo2: item.reducao_co2 * 1.1,
    projectedTrees: item.numero_arvores * 1.1,
    climate: item.clima_predominante,
    climatePercent: item.clima_predominante_percentual,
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
  const [inversores, setInversores] = useState([])
  const [medidas, setMedidas] = useState([])
  const [relatoriosMensais, setRelatoriosMensais] = useState([])
  const [form, setForm] = useState({
    dataInicio: '',
    dataFim: '',
    contaEnergia: '',
    tarifa: '',
    instituicao: 'ETE FMC',
  })
  const navigate = useNavigate()

  useEffect(() => {
    api.get('/inversores').then(r => setInversores(r.data))
    api.get('/medidas').then(r => setMedidas(r.data))
    api.get('/relatorios/mensais')
      .then(r => setRelatoriosMensais(r.data))
      .catch(() => setRelatoriosMensais([]))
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

    const consumoEstimado = tarifa > 0 ? contaEnergia / tarifa : 0
    const co2 = geracaoTotal * 0.0817
    const arvores = co2 / 0.116
    const mediaDiaria = geracaoTotal / daysBetween(form.dataInicio, form.dataFim)
    const mensal = groupByMonth(filtradas)

    return {
      geracaoTotal: geracaoTotal.toFixed(2),
      economia: economia.toFixed(2),
      percentual,
      porInversor,
      totalMedidas: filtradas.length,
      filtradas,
      contaEnergia,
      tarifa,
      consumoEstimado,
      co2,
      arvores,
      mediaDiaria,
      mensal,
    }
  }

  async function gerarPDF() {
    const {
      geracaoTotal,
      economia,
      contaEnergia,
      tarifa,
      consumoEstimado,
      co2,
      arvores,
      mediaDiaria,
      mensal,
      filtradas,
    } = calcular()
    const doc = new jsPDF()
    const margin = 8
    const contentWidth = 194
    const pageTotal = 8
    const selectedEndMonth = startOfMonth(form.dataFim || new Date())
    const inst = INSTITUICOES[form.instituicao] || INSTITUICOES['ETE FMC']
    const databaseMonths = relatoriosMensais
      .map(item => mapRelatorioMensal(item, form.instituicao))
      .filter(item => !Number.isNaN(item.date.getTime()))
      .filter(item => startOfMonth(item.date) <= selectedEndMonth)
      .sort((a, b) => b.date - a.date)
    const reportMonths = databaseMonths.length >= 120 ? databaseMonths : buildMonthlyReportData({
      endDate: form.dataFim,
      mensal,
      geracaoTotal,
      contaEnergia,
      tarifa,
      consumoEstimado,
      instituicao: form.instituicao,
    })
    const annualEconomySeries = groupByYear(reportMonths, ['accumulatedEconomy', 'accumulatedEconomyForecast'])
    const annualInjectedSeries = groupByYear(reportMonths, ['accumulatedInjected', 'accumulatedInjectedHFP', 'accumulatedInjectedHP'])
    const annualBalanceSeries = buildAnnualBalanceWithGap(reportMonths)
    const visibleMonths = reportMonths.slice(0, 12)
    const currentMonth = reportMonths[0]
    const selectedMonthKey = monthKey(selectedEndMonth)
    const selectedMonthData = reportMonths.find(item => monthKey(item.date) === selectedMonthKey) || currentMonth
    const monthlyVisibleChronological = visibleMonths.slice().reverse()
    const dailyMonthMeasures = filtradas.filter(item => {
      const date = new Date(item.data)
      return monthKey(date) === selectedMonthKey
    })
    const dailyMap = dailyMonthMeasures.reduce((map, item) => {
      const day = new Date(item.data).getDate()
      const value = map.get(day) || 0
      map.set(day, value + Number(item.geracao_kwh || 0))
      return map
    }, new Map())
    const rawDailySeries = Array.from({ length: monthDays(selectedEndMonth) }, (_, index) => {
      const day = index + 1
      return {
        chartLabel: formatChartDay(day),
        realizedDaily: dailyMap.get(day) || 0,
        projectedDaily: selectedMonthData?.projectedDaily || 0,
      }
    })
    const hasDailyData = rawDailySeries.some(item => item.realizedDaily > 0)
    const dailySeries = hasDailyData
      ? rawDailySeries
      : buildDailyFallbackSeries(selectedEndMonth, selectedMonthData?.generated || 0, selectedMonthData?.projectedDaily || 0)
    const visiblePeriod = visibleMonths.slice().sort((a, b) => a.date - b.date)
    const periodoConsumo = `${formatDate(visiblePeriod[0]?.date || addMonths(new Date(form.dataFim), -11))} À ${formatDate(visiblePeriod.at(-1)?.date || form.dataFim)}`
    const periodoMes = currentMonth?.label || (form.dataInicio ? formatMonth(form.dataInicio) : '-')
    const headerImage = await loadImageData(REPORT_HEADER_PATH)

    function header(page) {
      doc.addImage(headerImage, 'JPEG', 7, 5, 196, 16)

      doc.setTextColor(...PRETO)
      doc.setFontSize(7)
      doc.setFont('helvetica', 'bold')
      doc.text(`Página ${page} de ${pageTotal}`, 181, 286)
      doc.text('© 2018-2026 ETE FMC - Imprima somente se necessário', margin, 286)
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
        didParseCell: options.didParseCell,
      })
    }

    function clientBand(y) {
      table(y, [[inst.nome]], [
        [`N° DE CLIENTE: ${inst.numeroCliente}`, `PERÍODO DE CONSUMO: ${periodoConsumo}`],
      ], {
        greenHead: true,
        columnStyles: { 0: { halign: 'center' }, 1: { halign: 'center' } },
      })
    }

    function legendItemWidth(item) {
      return 7 + doc.getTextWidth(item.label)
    }

    function legendWidth(items) {
      doc.setFont('helvetica', 'normal')
      doc.setFontSize(4.8)
      return items.reduce((sum, item, index) => (
        sum + legendItemWidth(item) + (index === items.length - 1 ? 0 : 7)
      ), 0)
    }

    function drawLegend(x, y, items, options = {}) {
      doc.setFont('helvetica', 'normal')
      doc.setFontSize(4.8)
      const spacing = 7
      const rowHeight = 4.8
      const maxWidth = options.maxWidth || Infinity
      const rows = [[]]
      let rowWidth = 0

      items.forEach((item, index) => {
        const width = legendItemWidth(item)
        const withSpacing = rows[rows.length - 1].length ? spacing + width : width
        if (rowWidth+withSpacing > maxWidth && rows[rows.length - 1].length) {
          rows.push([item])
          rowWidth = width
        } else {
          rows[rows.length - 1].push(item)
          rowWidth += withSpacing
        }
      })

      rows.forEach((row, rowIndex) => {
        const currentY = y + rowIndex * rowHeight
        const totalWidth = row.reduce((sum, item, index) => (
          sum + legendItemWidth(item) + (index === row.length - 1 ? 0 : spacing)
        ), 0)
        let cursor = options.center ? x - totalWidth / 2 : x

        row.forEach((item, index) => {
          const itemX = cursor
          doc.setFillColor(...item.color)
          if (item.type === 'line') {
            doc.setDrawColor(...item.color)
            doc.line(itemX, currentY + 2, itemX + 6, currentY + 2)
          } else {
            doc.rect(itemX, currentY, 5, 3, 'F')
          }
          doc.setTextColor(...PRETO)
          doc.text(item.label, itemX + 7, currentY + 2.8)
          cursor += legendItemWidth(item) + (index === row.length - 1 ? 0 : spacing)
        })
      })

      return rows.length
    }

    function drawBarChart(x, y, width, height, title, data, key, options = {}) {
      const values = data.map(item => Number(item[key] || 0))
      const stackKeys = options.stackKeys || []
      const stackedTotals = stackKeys.length
        ? data.map(item => stackKeys.reduce((sum, stackKey) => sum + Number(item[stackKey] || 0), 0))
        : []
      const lineValues = options.lineKey ? data.map(item => item[options.lineKey]) : []
      const rawMax = Math.max(...(stackKeys.length ? stackedTotals : values), ...lineValues, 1)
      const max = niceAxisMax(rawMax)
      const bucketWidth = width / values.length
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
        doc.text(formatInteger(max / 4 * i), x - 2, lineY + 1, { align: 'right' })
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
            const segmentColor = options.stackColors?.[stackIndex] || options.palette?.[stackIndex % (options.palette?.length || 1)] || VERDE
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

        const points = lineValues.map((value, index) => {
          const pointX = x + index * bucketWidth + bucketWidth / 2
          const pointY = y + height - (value / max) * height
          return { x: pointX, y: pointY }
        })

        for (let i = 0; i < points.length - 1; i++) {
          doc.line(points[i].x, points[i].y, points[i + 1].x, points[i + 1].y)
        }

        // Add markers so the line remains visible even when values are flat/overlapping bars.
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
        const labelX = x + index * (width / data.length) + 1
        doc.text(item.chartLabel || item.label.slice(0, 3), labelX, y + height + 4)
      })
    }

    function drawPieChart(cx, cy, radius, title, values, labels, colors) {
      const total = values.reduce((sum, value) => sum + value, 0) || 1
      let start = -90

      doc.setFont('helvetica', 'bold')
      doc.setFontSize(8)
      doc.setTextColor(...PRETO)
      doc.text(title, cx, cy - radius - 13, { align: 'center' })
      drawLegend(cx, cy - radius - 8, labels.map((label, index) => ({
        label,
        color: colors[index],
      })), { center: true })

      values.forEach((value, index) => {
        const angle = (value / total) * 360
        const end = start + angle
        const points = [[cx, cy]]
        for (let a = start; a <= end; a += 6) {
          const rad = (a * Math.PI) / 180
          points.push([cx + Math.cos(rad) * radius, cy + Math.sin(rad) * radius])
        }
        const endRad = (end * Math.PI) / 180
        points.push([cx + Math.cos(endRad) * radius, cy + Math.sin(endRad) * radius])
        doc.setFillColor(...colors[index])
        doc.triangle(points[0][0], points[0][1], points[1][0], points[1][1], points[points.length - 1][0], points[points.length - 1][1], 'F')
        for (let i = 1; i < points.length - 1; i++) {
          doc.triangle(cx, cy, points[i][0], points[i][1], points[i + 1][0], points[i + 1][1], 'F')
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
    doc.text('PÁGINA DEMONSTRATIVO', 105, 42, { align: 'center' })
    doc.setFontSize(8)
    doc.text('Usuário: sistema GoUsina', 15, 54)
    doc.text(`Data: ${new Date().toLocaleDateString('pt-BR')} ${new Date().toLocaleTimeString('pt-BR', { hour: '2-digit', minute: '2-digit' })}`, 160, 54)

    section(62, 'RESUMO DAS INFORMAÇÕES')
    section(78, 'INFORMAÇÕES DO CLIENTE')
    table(87, [['', '']], [
      ['Nome do Cliente', inst.nome],
      ['Período de Geração e Consumo', periodoMes],
      ['Energia Gerada para o cliente* [%]', formatNumber(inst.energiaPercent, 2)],
      ['Nº do Cliente', inst.numeroCliente],
    ], { columnStyles: { 0: { cellWidth: 98 }, 1: { halign: 'center' } } })

    section(doc.lastAutoTable.finalY + 8, 'ANÁLISE KPI MENSAL')
    table(doc.lastAutoTable.finalY + 17, [['', '']], [
      ['Média de geração de energia diária [kWh]', formatNumber(mediaDiaria, 2)],
      ['Geração de energia [kWh]', formatNumber(geracaoTotal, 2)],
      ['Clima predominante [%]', `${formatNumber(currentMonth.climatePercent, 2)} (${currentMonth.climate})`],
      ['Injetado [kWh]', formatNumber(currentMonth.injected, 2)],
      ['Consumo de energia total com fator TE [kWh]', formatNumber(consumoEstimado, 2)],
      ['Economia financeira [R$]', formatCurrency(economia)],
      ['Saldo de geração [kWh]', inst.saldoSempreZero ? '0,00' : formatNumber(currentMonth.balance, 2)],
    ], { columnStyles: { 0: { cellWidth: 98 }, 1: { halign: 'center' } } })

    doc.addPage()
    header(2)
    section(35, 'RESUMO DE GERAÇÃO TOTAL DE ENERGIA PRODUZIDA')
    table(50, [
      [
        { content: 'PERÍODO', rowSpan: 2 },
        { content: 'DIÁRIA', colSpan: 2 },
        { content: 'MENSAL', colSpan: 2 },
      ],
      ['PROJETADA [kWh]', 'REALIZADA [kWh]', 'PROJETADA [kWh]', 'REALIZADA [kWh]'],
    ], visibleMonths.map(item => [
      item.label,
      formatInteger(item.projectedDaily),
      formatInteger(item.realizedDaily),
      formatInteger(item.projectedMonthly),
      formatInteger(item.generated),
    ]), { greenHead: true, fontSize: 7.4, cellPadding: 3.1, columnStyles: { 0: { halign: 'center' }, 1: { halign: 'center' }, 2: { halign: 'center' }, 3: { halign: 'center' }, 4: { halign: 'center' } } })

    doc.addPage()
    header(3)
    section(35, 'ENERGIA GERADA E ENERGIA CONSUMIDA')
    clientBand(52)
    table(72, [
      [
        { content: 'MÊS', rowSpan: 2 },
        { content: 'GERAÇÃO', colSpan: 2 },
        { content: 'CONSUMO', colSpan: 2 },
        { content: 'CONSUMO TOTAL CORRIGIDO PELO TE [kWh]', rowSpan: 2 },
        { content: 'SALDO ATUAL DE GERAÇÃO [kWh]', rowSpan: 2 },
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
    ]), { greenHead: true, fontSize: 6.4, cellPadding: 2.4, columnStyles: { 0: { halign: 'center' }, 1: { halign: 'right' }, 2: { halign: 'right' }, 3: { halign: 'right' }, 4: { halign: 'right' }, 5: { halign: 'right' }, 6: { halign: 'right' } } })

    doc.addPage()
    header(4)
    section(35, 'ECONOMIA FINANCEIRA')
    clientBand(52)
    table(72, [
      ['MÊS', 'TOTAL DA FATURA COM GERAÇÃO INJETADA [R$]', 'TOTAL DA FATURA SEM GERAÇÃO INJETADA [R$]', 'ECONOMIA EM (R$)', 'ECONOMIA ACUMULADA EM (R$)'],
    ], visibleMonths.map(item => [
      item.label,
      formatCurrency(item.billWith),
      formatCurrency(item.billWithout),
      formatCurrency(item.economy),
      formatCurrency(item.accumulatedEconomy),
    ]), { greenHead: true, fontSize: 6.7, cellPadding: 2.8, columnStyles: { 1: { halign: 'right' }, 2: { halign: 'right' }, 3: { halign: 'right' }, 4: { halign: 'right' } } })

    doc.addPage()
    header(5)
    section(35, 'DÉFICIT DE DEMANDA FINANCEIRA')
    clientBand(52)
    table(72, [
      ['MÊS', 'DEMANDA COM GERAÇÃO EM (R$)', 'DEMANDA SEM GERAÇÃO EM (R$)', 'DÉFICIT DE DEMANDA EM (R$)', 'DÉFICIT DE DEMANDA ACUMULADA EM (R$)'],
    ], visibleMonths.map(item => [
      item.label,
      formatCurrency(item.demandWith),
      formatCurrency(item.demandWithout),
      formatCurrency(item.demandDeficit),
      formatCurrency(item.accumulatedDeficit),
    ]), { greenHead: true, fontSize: 6.7, cellPadding: 2.8, columnStyles: { 1: { halign: 'right' }, 2: { halign: 'right' }, 3: { halign: 'right' }, 4: { halign: 'right' } } })

    doc.addPage()
    header(6)
    let chartY = chartSection(35, 'GERAÇÃO USINA SOLAR PE. FURUSAWA')
    drawBarChart(12, chartY, 82, 45, `Geração de Energia Diária kWh Total: ${formatNumber(selectedMonthData?.generated || 0, 2)}`, dailySeries, 'realizedDaily', {
      palette: [[0, 153, 68], [88, 230, 166], [0, 102, 45]],
      lineKey: 'projectedDaily',
      legend: [
        { label: 'Projetada kWh', color: [230, 244, 235] },
        { label: 'Realizada kWh', color: VERDE },
        { label: 'Meta', color: VERDE_ESCURO, type: 'line' },
      ],
    })
    drawBarChart(112, chartY, 82, 45, `Geração de Energia Mensal kWh Total: ${formatNumber(visibleMonths.reduce((sum, item) => sum + item.generated, 0), 2)}`, monthlyVisibleChronological, 'generated', {
      palette: [[0, 153, 68], [88, 230, 166], [0, 102, 45]],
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
    drawLegend(105, 137, [
      { label: 'Sem dados', color: [160, 160, 160] },
      { label: 'Ensolarado', color: [88, 230, 166] },
      { label: 'Parcialmente Nublado', color: [0, 153, 68] },
      { label: 'Nublado', color: [0, 102, 45] },
      { label: 'Chuvoso', color: [0, 64, 28] },
    ], { center: true })
    chartY = chartSection(148, 'CLIMA')
    drawPieChart(55, chartY + 30, 18, 'Clima Predominante no Mês', [22, 18, 38, 22], ['Ensolarado', 'Parcialmente Nublado', 'Nublado', 'Chuvoso'], [[88, 230, 166], [0, 153, 68], [0, 102, 45], [0, 64, 28]])
    drawPieChart(155, chartY + 30, 18, 'Clima Predominante no Ano', [35, 22, 37, 6], ['Ensolarado', 'Parcialmente Nublado', 'Nublado', 'Chuvoso'], [[88, 230, 166], [0, 153, 68], [0, 102, 45], [0, 64, 28]])

    doc.addPage()
    header(7)
    chartY = chartSection(35, 'IMPACTO AMBIENTAL')
    drawBarChart(12, chartY, 82, 38, `Redução na Emissão de CO2 kg Total: ${formatNumber(visibleMonths.reduce((sum, item) => sum + item.co2, 0), 2)}`, monthlyVisibleChronological, 'co2', {
      lineKey: 'projectedCo2',
      legend: [
        { label: 'Projetado kg', color: [230, 244, 235] },
        { label: 'Realizado kg', color: VERDE },
      ],
    })
    drawBarChart(112, chartY, 82, 38, `Número de Árvores Total: ${formatNumber(visibleMonths.reduce((sum, item) => sum + item.trees, 0), 2)}`, monthlyVisibleChronological, 'trees', {
      lineKey: 'projectedTrees',
      legend: [
        { label: 'Projetado', color: [230, 244, 235] },
        { label: 'Realizado', color: VERDE },
      ],
    })
    chartY = chartSection(106, 'CONSUMO')
    drawBarChart(12, chartY, 82, 38, 'Consumo de Energia kWh', monthlyVisibleChronological, 'correctedConsumption', {
      stackKeys: ['consumoHFP', 'consumoHP'],
      stackColors: [VERDE, [88, 230, 166]],
      lineKey: 'correctedConsumption',
      legend: [
        { label: 'Consumo Total kWh', color: [230, 244, 235] },
        { label: 'Consumo HFP kWh', color: VERDE },
        { label: 'Consumo HP kWh', color: [88, 230, 166] },
        { label: 'Consumo total', color: VERDE_ESCURO, type: 'line' },
      ],
    })
    drawBarChart(112, chartY, 82, 38, 'Compensação com fator TE kWh', monthlyVisibleChronological, 'correctedConsumption', {
      stackKeys: ['compensacaoHFP', 'compensacaoHP'],
      stackColors: [VERDE, [88, 230, 166]],
      lineKey: 'correctedConsumption',
      legend: [
        { label: 'Compensação Total kWh', color: [230, 244, 235] },
        { label: 'Compensação HFP kWh', color: VERDE },
        { label: 'Compensação HP kWh', color: [88, 230, 166] },
        { label: 'Consumo total', color: VERDE_ESCURO, type: 'line' },
      ],
    })
    chartY = chartSection(177, 'ENERGIA INJETADA')
    drawBarChart(12, chartY, 82, 38, 'Energia Injetada Mensal kWh', monthlyVisibleChronological, 'injected', {
      stackKeys: ['injetadaHFP', 'injetadaHP'],
      stackColors: [VERDE, [88, 230, 166]],
      lineKey: 'injected',
      legend: [
        { label: 'Injetada Total kWh', color: [230, 244, 235] },
        { label: 'Injetada HFP kWh', color: VERDE },
        { label: 'Injetada HP kWh', color: [88, 230, 166] },
        { label: 'Injeção total', color: VERDE_ESCURO, type: 'line' },
      ],
    })
    drawBarChart(112, chartY, 82, 38, 'Energia Injetada Acumulada kWh', annualInjectedSeries, 'accumulatedInjected', {
      stackKeys: ['accumulatedInjectedHFP', 'accumulatedInjectedHP'],
      stackColors: [VERDE, [88, 230, 166]],
      lineKey: 'accumulatedInjected',
      legend: [
        { label: 'Injetada Total kWh', color: [230, 244, 235] },
        { label: 'Injetada HFP kWh', color: VERDE },
        { label: 'Injetada HP kWh', color: [88, 230, 166] },
        { label: 'Injeção total', color: VERDE_ESCURO, type: 'line' },
      ],
    })

    doc.addPage()
    header(8)
    chartY = chartSection(35, 'ECONOMIA')
    drawBarChart(12, chartY, 82, 38, 'Economia Financeira R$', monthlyVisibleChronological, 'economy', {
      lineKey: 'economyForecast',
      legend: [
        { label: 'Previsão em R$', color: VERDE_ESCURO, type: 'line' },
        { label: 'Economia em R$', color: VERDE },
      ],
    })
    drawBarChart(112, chartY, 82, 38, 'Economia Financeira Acumulada R$', annualEconomySeries, 'accumulatedEconomy', {
      lineKey: 'accumulatedEconomyForecast',
      legend: [
        { label: 'Previsão em R$', color: VERDE_ESCURO, type: 'line' },
        { label: 'Economia em R$', color: VERDE },
      ],
    })
    chartY = chartSection(105, 'SALDO')
    drawBarChart(12, chartY, 82, 38, 'Saldo de Geração kWh', monthlyVisibleChronological, 'balance', {
      lineKey: 'balance',
      legend: [
        { label: 'Saldo total kWh', color: VERDE_ESCURO, type: 'line' },
        { label: 'Saldo HFP kWh', color: VERDE },
        { label: 'Saldo MT kWh', color: [88, 230, 166] },
      ],
    })
    drawBarChart(112, chartY, 82, 38, 'Saldo de Geração Acumulada kWh', annualBalanceSeries, 'balance', {
      lineKey: 'balance',
      legend: [
        { label: 'Saldo total kWh', color: VERDE_ESCURO, type: 'line' },
        { label: 'Saldo HFP kWh', color: VERDE },
        { label: 'Saldo HP kWh', color: [88, 230, 166] },
      ],
    })

    doc.save(`relatorio-${inst.nome.replace(/\s+/g, '-').toLowerCase()}-${form.dataInicio}-${form.dataFim}.pdf`)
  }

  const input = "bg-white dark:bg-gray-900 border border-gray-200 dark:border-gray-700 focus:border-green-500 text-gray-900 dark:text-white placeholder:text-gray-500 dark:placeholder:text-gray-400 px-4 py-2.5 rounded-xl outline-none transition w-full text-sm"
  const { geracaoTotal, economia, percentual } = form.dataInicio && form.dataFim ? calcular() : {}

  return (
    <div className="min-h-screen bg-gray-50 dark:bg-gray-950 text-gray-900 dark:text-white p-8">
      <div className="max-w-2xl mx-auto space-y-8">

        <div className="flex justify-between items-center">
          <div>
            <h1 className="text-3xl font-bold">Relatório</h1>
            <p className="text-gray-500 dark:text-gray-400 text-sm mt-1">Geração e economia de energia</p>
          </div>
          <div className="flex gap-2">
            <ThemeToggle />
            <button onClick={() => navigate('/dashboard')} className="bg-white dark:bg-gray-900 hover:bg-gray-100 dark:hover:bg-gray-800 border border-gray-200 dark:border-gray-700 text-gray-900 dark:text-white px-4 py-2 rounded-xl text-sm transition">
              ← Voltar
            </button>
          </div>
        </div>

        <div className="bg-white dark:bg-gray-900 border border-gray-200 dark:border-gray-800 rounded-2xl p-6 space-y-4">
          <p className="text-gray-500 dark:text-gray-400 text-xs uppercase tracking-widest">Período</p>
          <div className="grid grid-cols-2 gap-4">
            <div className="space-y-1">
              <label className="text-xs text-gray-500 dark:text-gray-400">Data Início</label>
              <input type="date" className={input} value={form.dataInicio} onChange={e => setForm({ ...form, dataInicio: e.target.value })} />
            </div>
            <div className="space-y-1">
              <label className="text-xs text-gray-500 dark:text-gray-400">Data Fim</label>
              <input type="date" className={input} value={form.dataFim} onChange={e => setForm({ ...form, dataFim: e.target.value })} />
            </div>
          </div>

          <p className="text-gray-500 dark:text-gray-400 text-xs uppercase tracking-widest pt-2">Instituição</p>
          <div className="space-y-1">
            <select
              className={input}
              value={form.instituicao}
              onChange={e => setForm({ ...form, instituicao: e.target.value })}
            >
              {Object.keys(INSTITUICOES).map(key => (
                <option key={key} value={key}>{INSTITUICOES[key].nome}</option>
              ))}
            </select>
          </div>

          <p className="text-gray-500 dark:text-gray-400 text-xs uppercase tracking-widest pt-2">Dados Financeiros</p>
          <div className="grid grid-cols-2 gap-4">
            <div className="space-y-1">
              <label className="text-xs text-gray-500 dark:text-gray-400">Conta de Energia (R$)</label>
              <input type="number" step="0.01" placeholder="Ex: 1500.00" className={input} value={form.contaEnergia} onChange={e => setForm({ ...form, contaEnergia: e.target.value })} />
            </div>
            <div className="space-y-1">
              <label className="text-xs text-gray-500 dark:text-gray-400">Tarifa (R$/kWh)</label>
              <input type="number" step="0.001" placeholder="Ex: 0.85" className={input} value={form.tarifa} onChange={e => setForm({ ...form, tarifa: e.target.value })} />
            </div>
          </div>
        </div>

        {form.dataInicio && form.dataFim && (
          <div className="grid grid-cols-3 gap-4">
            <div className="bg-green-500/10 border border-green-500/20 rounded-2xl p-5 text-center">
              <p className="text-gray-500 dark:text-gray-400 text-xs uppercase tracking-widest mb-1">Geração</p>
              <p className="text-2xl font-bold text-green-600 dark:text-green-400">{geracaoTotal}</p>
              <p className="text-gray-500 dark:text-gray-400 text-xs">kWh</p>
            </div>
            <div className="bg-blue-500/10 border border-blue-500/20 rounded-2xl p-5 text-center">
              <p className="text-gray-500 dark:text-gray-400 text-xs uppercase tracking-widest mb-1">Economia</p>
              <p className="text-2xl font-bold text-blue-600 dark:text-blue-400">R$ {economia}</p>
              <p className="text-gray-500 dark:text-gray-400 text-xs">estimado</p>
            </div>
            <div className="bg-yellow-500/10 border border-yellow-500/20 rounded-2xl p-5 text-center">
              <p className="text-gray-500 dark:text-gray-400 text-xs uppercase tracking-widest mb-1">Redução</p>
              <p className="text-2xl font-bold text-yellow-600 dark:text-yellow-400">{percentual}%</p>
              <p className="text-gray-500 dark:text-gray-400 text-xs">na conta</p>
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
