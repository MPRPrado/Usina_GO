import { useEffect, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import api from '../services/api'
import heroImg from '../assets/hero.png'
import ThemeToggle from '../components/ThemeToggle'

const dadosEmpreendimento = [
  { valor: '15 MIL', unidade: 'm²', label: 'Área Total' },
  { valor: '4.200', unidade: 'painéis', label: 'Painéis Solares' },
  { valor: '1,113', unidade: 'MWp', label: 'Potência Instalada' },
  { valor: '1,5', unidade: 'GWh/ano', label: 'Geração Anual' },
  { valor: '582', unidade: 'ton CO₂/ano', label: 'Redução de Emissões' },
  { valor: '5 MIL', unidade: 'árvores', label: 'Equiv. Plantio' },
  { valor: '860', unidade: 'casas/dia', label: 'Demanda Equivalente' },
]

function CountUp({ value, decimals = 0 }) {
  const [display, setDisplay] = useState(0)
  useEffect(() => {
    if (!value) return
    let start = 0
    const end = parseFloat(value)
    const duration = 1800
    const step = 16
    const increment = end / (duration / step)
    const timer = setInterval(() => {
      start += increment
      if (start >= end) { setDisplay(end); clearInterval(timer) }
      else setDisplay(start)
    }, step)
    return () => clearInterval(timer)
  }, [value])
  return <>{display.toFixed(decimals)}</>
}

export default function LandingPage() {
  const [stats, setStats] = useState(null)
  const navigate = useNavigate()

  useEffect(() => {
    api.get('/stats').then(r => setStats(r.data)).catch(() => {})
  }, [])

  const co2 = stats ? (stats.geracao_total * 0.0817).toFixed(0) : '0'

  return (
    <div className="min-h-screen bg-white dark:bg-gray-950 text-gray-900 dark:text-white font-sans">

      {/* Navbar */}
      <nav className="fixed top-0 left-0 right-0 z-50 bg-white/95 dark:bg-gray-950/95 backdrop-blur border-b border-gray-100 dark:border-gray-800 shadow-sm">
        <div className="max-w-6xl mx-auto px-8 h-16 flex items-center justify-between">
          <div className="flex items-center gap-2.5">
            <div className="w-8 h-8 bg-green-600 rounded-lg flex items-center justify-center">
              <span className="text-white text-sm">⚡</span>
            </div>
            <span className="font-bold text-gray-900 dark:text-white text-sm tracking-tight">Usina Solar Padre Furusawa</span>
          </div>
          <div className="flex items-center gap-4">
            <a href="#dados" onClick={e => { e.preventDefault(); document.getElementById('dados')?.scrollIntoView({ behavior: 'smooth' }) }}
              className="text-gray-500 dark:text-gray-400 hover:text-green-600 dark:hover:text-green-400 text-sm transition hidden md:block cursor-pointer">Dados</a>
            <a href="#inversores" onClick={e => { e.preventDefault(); document.getElementById('inversores')?.scrollIntoView({ behavior: 'smooth' }) }}
              className="text-gray-500 dark:text-gray-400 hover:text-green-600 dark:hover:text-green-400 text-sm transition hidden md:block cursor-pointer">Inversores</a>
            <a href="#ceden" onClick={e => { e.preventDefault(); document.getElementById('ceden')?.scrollIntoView({ behavior: 'smooth' }) }}
              className="text-gray-500 dark:text-gray-400 hover:text-green-600 dark:hover:text-green-400 text-sm transition hidden md:block cursor-pointer">CEDEN</a>
            <ThemeToggle />
            <button onClick={() => navigate('/login')}
              className="bg-green-600 hover:bg-green-700 text-white px-5 py-2 rounded-xl text-sm font-semibold transition">
              Acessar Sistema
            </button>
          </div>
        </div>
      </nav>

      {/* Hero — fundo é foto, não muda com tema */}
      <div className="relative h-screen flex items-end overflow-hidden pt-16">
        <img src={heroImg} alt="Usina Solar Padre Furusawa" className="absolute inset-0 w-full h-full object-cover object-center" />
        <div className="absolute inset-0 bg-gradient-to-t from-black via-black/50 to-black/10" />
        <div className="relative z-10 w-full max-w-6xl mx-auto px-8 pb-20">
          <div className="max-w-2xl">
            <span className="inline-flex items-center gap-2 bg-green-500/20 border border-green-400/30 text-green-300 text-xs uppercase tracking-widest px-4 py-1.5 rounded-full mb-6">
              <span className="w-1.5 h-1.5 rounded-full bg-green-400 animate-pulse"></span>
              Sistema Ativo
            </span>
            <h1 className="text-5xl md:text-6xl font-bold text-white leading-tight mb-4">
              Usina Solar<br />
              <span className="text-green-400">Padre Furusawa</span>
            </h1>
            <p className="text-gray-300 text-base leading-relaxed mb-8 max-w-lg">
              Inaugurada em 23 de junho de 2018 no Campus da ETE FMC — uma iniciativa da ANEAS em prol da sustentabilidade e da missão da Companhia de Jesus.
            </p>
            <div className="flex gap-3 flex-wrap">
              <button onClick={() => navigate('/login')}
                className="bg-green-600 hover:bg-green-500 text-white px-7 py-3 rounded-xl font-semibold text-sm transition shadow-lg shadow-green-900/30">
                Acessar o Sistema →
              </button>
              <button onClick={() => document.getElementById('dados')?.scrollIntoView({ behavior: 'smooth' })}
                className="bg-white/10 hover:bg-white/20 border border-white/20 text-white px-7 py-3 rounded-xl font-semibold text-sm transition backdrop-blur">
                Saiba Mais ↓
              </button>
            </div>
          </div>
        </div>
      </div>

      {/* Stats — fundo verde fixo, sempre legível */}
      <div className="bg-green-600">
        <div className="max-w-6xl mx-auto px-8 py-12">
          <div className="grid grid-cols-2 md:grid-cols-4 gap-8 text-center text-white">
            <div>
              <p className="text-4xl font-bold">{stats ? <CountUp value={stats.total_inversores} /> : '—'}</p>
              <p className="text-green-200 text-sm mt-1.5">Inversores Ativos</p>
            </div>
            <div>
              <p className="text-4xl font-bold">{stats ? <CountUp value={stats.geracao_total} decimals={1} /> : '—'}</p>
              <p className="text-green-200 text-sm mt-1.5">kWh Gerados</p>
            </div>
            <div>
              <p className="text-4xl font-bold">{stats ? <CountUp value={co2} /> : '—'} <span className="text-2xl font-normal">kg</span></p>
              <p className="text-green-200 text-sm mt-1.5">CO₂ não emitido</p>
            </div>
            <div>
              <p className="text-4xl font-bold">{stats ? <CountUp value={stats.total_medidas} /> : '—'}</p>
              <p className="text-green-200 text-sm mt-1.5">Registros de Medição</p>
            </div>
          </div>
        </div>
      </div>

      {/* Dados */}
      <div id="dados" className="bg-gray-50 dark:bg-gray-900 py-24">
        <div className="max-w-6xl mx-auto px-8">
          <div className="text-center mb-14">
            <p className="text-green-600 dark:text-green-400 text-xs uppercase tracking-widest mb-2">Empreendimento</p>
            <h2 className="text-4xl font-bold text-gray-900 dark:text-white">Dados do Projeto</h2>
          </div>
          <div className="grid grid-cols-2 md:grid-cols-4 gap-4">
            {dadosEmpreendimento.map((d, i) => (
              <div key={i} className="bg-white dark:bg-gray-800 border border-gray-100 dark:border-gray-700 rounded-2xl p-6 text-center shadow-sm hover:bg-gray-50 dark:hover:bg-gray-700 transition-colors duration-200">
                <p className="text-3xl font-bold text-green-600 dark:text-green-400">{d.valor}</p>
                <p className="text-gray-400 dark:text-gray-500 text-xs mt-1">{d.unidade}</p>
                <div className="w-8 h-0.5 bg-green-200 dark:bg-green-800 mx-auto my-3"></div>
                <p className="text-gray-700 dark:text-gray-300 text-sm font-medium">{d.label}</p>
              </div>
            ))}
          </div>
        </div>
      </div>

      {/* Inversores */}
      {stats?.geracao_por_inversor?.length > 0 && (
        <div id="inversores" className="bg-white dark:bg-gray-950 py-24">
          <div className="max-w-6xl mx-auto px-8">
            <div className="text-center mb-14">
              <p className="text-green-600 dark:text-green-400 text-xs uppercase tracking-widest mb-2">Monitoramento</p>
              <h2 className="text-4xl font-bold text-gray-900 dark:text-white">Inversores da Usina</h2>
            </div>
            <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
              {stats.geracao_por_inversor.map(inv => (
                <div key={inv.id} className="border border-gray-100 dark:border-gray-800 rounded-2xl p-7 shadow-sm hover:bg-gray-50 dark:hover:bg-gray-900 transition-colors duration-200">
                  <div className="flex items-center justify-between mb-4">
                    <div className="flex items-center gap-2">
                      <span className="w-2.5 h-2.5 rounded-full bg-green-500 animate-pulse"></span>
                      <p className="text-green-600 dark:text-green-400 font-bold text-lg">{inv.nome}</p>
                    </div>
                    <span className="bg-green-50 dark:bg-green-900/30 text-green-600 dark:text-green-400 text-xs font-medium px-2.5 py-1 rounded-full border border-green-100 dark:border-green-800">Online</span>
                  </div>
                  <p className="text-gray-400 dark:text-gray-500 text-sm mb-6">{inv.localizacao}</p>
                  <div className="bg-green-50 dark:bg-green-900/20 rounded-xl p-5 border border-green-100 dark:border-green-800">
                    <p className="text-gray-400 dark:text-gray-500 text-xs uppercase tracking-widest mb-2">Geração Total</p>
                    <p className="text-3xl font-bold text-gray-900 dark:text-white">
                      {inv.geracao.toFixed(1)}
                      <span className="text-base font-normal text-gray-400 dark:text-gray-500 ml-1">kWh</span>
                    </p>
                  </div>
                </div>
              ))}
            </div>
          </div>
        </div>
      )}

      {/* Sobre */}
      <div className="bg-gray-50 dark:bg-gray-900 py-24">
        <div className="max-w-6xl mx-auto px-8">
          <div className="text-center mb-14">
            <p className="text-green-600 dark:text-green-400 text-xs uppercase tracking-widest mb-2">Sobre</p>
            <h2 className="text-4xl font-bold text-gray-900 dark:text-white">Missão e Sustentabilidade</h2>
          </div>
          <div className="grid md:grid-cols-2 gap-6">
            <div className="bg-white dark:bg-gray-800 rounded-2xl p-8 shadow-sm border border-gray-100 dark:border-gray-700 hover:bg-gray-50 dark:hover:bg-gray-700 transition-colors duration-200">
              <div className="w-12 h-12 bg-green-100 dark:bg-green-900/30 rounded-2xl flex items-center justify-center mb-5">
                <span className="text-xl">🌿</span>
              </div>
              <h3 className="font-bold text-gray-900 dark:text-white text-lg mb-3">Compromisso Ambiental</h3>
              <p className="text-gray-500 dark:text-gray-400 text-sm leading-relaxed">
                Como atenta o Projeto Educativo Comum da Rede Jesuíta de Educação, trata-se de <span className="italic text-gray-700 dark:text-gray-300">"uma questão de articulação entre fé e justiça e de opção pelos pobres, a inclusão das questões que envolvem a sustentabilidade ambiental do planeta"</span>.
              </p>
            </div>
            <div className="bg-white dark:bg-gray-800 rounded-2xl p-8 shadow-sm border border-gray-100 dark:border-gray-700 hover:bg-gray-50 dark:hover:bg-gray-700 transition-colors duration-200">
              <div className="w-12 h-12 bg-green-100 dark:bg-green-900/30 rounded-2xl flex items-center justify-center mb-5">
                <span className="text-xl">🏫</span>
              </div>
              <h3 className="font-bold text-gray-900 dark:text-white text-lg mb-3">Impacto Social</h3>
              <p className="text-gray-500 dark:text-gray-400 text-sm leading-relaxed">
                A redução de gastos em energia elétrica proporcionará mais recursos para a missão da Companhia de Jesus do Brasil, voltadas à educação e ações sociais. Abastece os Colégios da Rede Jesuíta de Educação de Minas Gerais.
              </p>
            </div>
          </div>
        </div>
      </div>

      {/* CEDEN */}
      <div id="ceden" className="bg-white dark:bg-gray-950 py-24">
        <div className="max-w-6xl mx-auto px-8">
          <div className="text-center mb-14">
            <p className="text-green-600 dark:text-green-400 text-xs uppercase tracking-widest mb-2">Desenvolvido por</p>
            <h2 className="text-4xl font-bold text-gray-900 dark:text-white">CEDEN</h2>
            <p className="text-gray-400 dark:text-gray-500 text-sm mt-2">Centro de Desenvolvimento e Negócios — ETE FMC</p>
          </div>
          <div className="grid md:grid-cols-2 gap-6 mb-8">
            <div className="bg-gray-50 dark:bg-gray-900 rounded-2xl p-8 border border-gray-100 dark:border-gray-800 hover:bg-gray-100 dark:hover:bg-gray-800 transition-colors duration-200">
              <div className="w-12 h-12 bg-green-100 dark:bg-green-900/30 rounded-2xl flex items-center justify-center mb-5">
                <span className="text-xl">🏢</span>
              </div>
              <h3 className="font-bold text-gray-900 dark:text-white text-lg mb-3">Quem somos</h3>
              <p className="text-gray-500 dark:text-gray-400 text-sm leading-relaxed">
                O Centro de Desenvolvimento e Negócios é um departamento da ETE FMC preparado para oferecer serviços através do uso de laboratórios e equipamentos de ponta, para realização de treinamentos, execução de projetos, locação de infraestrutura e terceirização de mão de obra especializada.
              </p>
            </div>
            <div className="bg-gray-50 dark:bg-gray-900 rounded-2xl p-8 border border-gray-100 dark:border-gray-800 hover:bg-gray-100 dark:hover:bg-gray-800 transition-colors duration-200">
              <div className="w-12 h-12 bg-green-100 dark:bg-green-900/30 rounded-2xl flex items-center justify-center mb-5">
                <span className="text-xl">🤝</span>
              </div>
              <h3 className="font-bold text-gray-900 dark:text-white text-lg mb-3">Nossa Estrutura</h3>
              <p className="text-gray-500 dark:text-gray-400 text-sm leading-relaxed">
                O CEDEN possui um espaço dedicado e separado do universo acadêmico com o intuito de garantir o absoluto sigilo, dedicação na prestação de serviços e contamos com uma equipe formada por técnicos e engenheiros, além do suporte de docentes e pesquisadores vinculados à ETE FMC.
              </p>
            </div>
          </div>
          <div className="bg-green-50 dark:bg-green-900/20 border border-green-100 dark:border-green-800 rounded-2xl p-6 grid grid-cols-1 md:grid-cols-3 gap-6 text-center">
            <div>
              <p className="text-gray-400 dark:text-gray-500 text-xs uppercase tracking-widest mb-1">Telefone</p>
              <p className="text-gray-900 dark:text-white font-semibold">(35) 3473-3600</p>
              <p className="text-gray-400 dark:text-gray-500 text-xs mt-0.5">Ramal 635</p>
            </div>
            <div className="border-t md:border-t-0 md:border-l md:border-r border-green-200 dark:border-green-800 pt-4 md:pt-0">
              <p className="text-gray-400 dark:text-gray-500 text-xs uppercase tracking-widest mb-1">E-mail</p>
              <a href="mailto:ceden@etefmc.com.br" className="text-green-600 dark:text-green-400 font-semibold hover:text-green-700 dark:hover:text-green-300 transition">
                ceden@etefmc.com.br
              </a>
            </div>
            <div>
              <p className="text-gray-400 dark:text-gray-500 text-xs uppercase tracking-widest mb-1">Instituição</p>
              <p className="text-gray-900 dark:text-white font-semibold">ETE FMC</p>
            </div>
          </div>
        </div>
      </div>

      {/* CTA — fundo verde fixo */}
      <div className="bg-green-600 py-20 text-center">
        <div className="max-w-2xl mx-auto px-8">
          <h2 className="text-4xl font-bold text-white mb-4">Acesse o Sistema de Monitoramento</h2>
          <p className="text-green-200 text-sm mb-8 leading-relaxed">Acompanhe em tempo real a geração de energia, visualize gráficos e gere relatórios detalhados.</p>
          <button onClick={() => navigate('/login')}
            className="bg-white hover:bg-gray-50 text-green-700 px-10 py-3.5 rounded-xl font-bold text-sm transition shadow-xl shadow-green-900/20">
            Entrar no Sistema →
          </button>
        </div>
      </div>

      {/* Footer */}
      <footer className="bg-gray-900 dark:bg-black py-10">
        <div className="max-w-6xl mx-auto px-8 flex flex-col md:flex-row items-center justify-between gap-4">
          <div className="flex items-center gap-2.5">
            <div className="w-7 h-7 bg-green-600 rounded-lg flex items-center justify-center">
              <span className="text-white text-xs">⚡</span>
            </div>
            <span className="text-gray-400 text-sm">Usina Solar Padre Furusawa</span>
          </div>
          <p className="text-gray-600 text-xs">ANEAS / Companhia de Jesus do Brasil — Desenvolvido pelo CEDEN · ETE FMC</p>
        </div>
      </footer>

    </div>
  )
}
