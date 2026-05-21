package models

import "time"

type SolarUsuario struct {
	ID           int        `gorm:"column:id;primaryKey"`
	Nome         string     `gorm:"column:nome"`
	Usuario      string     `gorm:"column:usuario"`
	Tipo         *int       `gorm:"column:tipo"`
	EmpresaID    *int       `gorm:"column:empresa_id"`
	Email        string     `gorm:"column:email"`
	Senha        string     `gorm:"column:senha"`
	Status       *int       `gorm:"column:status"`
	Skin         string     `gorm:"column:skin"`
	AlterarSenha *int       `gorm:"column:alterar_senha"`
	Colunas      *int       `gorm:"column:colunas"`
	Created      *time.Time `gorm:"column:created"`
	Modified     *time.Time `gorm:"column:modified"`
}

func (SolarUsuario) TableName() string {
	return "usuarios"
}

type SolarUsuarioLocalColetaPermissao struct {
	ID            int        `gorm:"column:id;primaryKey"`
	UsuarioID     *int       `gorm:"column:usuario_id"`
	LocalColetaID *int       `gorm:"column:local_coleta_id"`
	Created       *time.Time `gorm:"column:created"`
	Modified      *time.Time `gorm:"column:modified"`
}

func (SolarUsuarioLocalColetaPermissao) TableName() string {
	return "usuarios_locais_coletas_permissoes"
}

type SolarEmpresa struct {
	ID        int        `gorm:"column:id;primaryKey"`
	Nome      string     `gorm:"column:nome"`
	Descricao string     `gorm:"column:descricao"`
	Cidade    string     `gorm:"column:cidade"`
	Created   *time.Time `gorm:"column:created"`
	Modified  *time.Time `gorm:"column:modified"`
}

func (SolarEmpresa) TableName() string {
	return "empresas"
}

type SolarLocalColeta struct {
	ID        int        `gorm:"column:id;primaryKey"`
	Menu      string     `gorm:"column:menu"`
	Nome      string     `gorm:"column:nome"`
	Descricao string     `gorm:"column:descricao"`
	Cidade    string     `gorm:"column:cidade"`
	URL       string     `gorm:"column:url"`
	EmpresaID *int       `gorm:"column:empresa_id"`
	Tipo      *int       `gorm:"column:tipo"`
	Status    *int       `gorm:"column:status"`
	Created   *time.Time `gorm:"column:created"`
	Modified  *time.Time `gorm:"column:modified"`
	Latitude  string     `gorm:"column:latitude"`
	Longitude string     `gorm:"column:longitude"`
	Inicio    *int64     `gorm:"column:inicio"`
	Fim       *int64     `gorm:"column:fim"`
}

func (SolarLocalColeta) TableName() string {
	return "locais_coletas"
}

type SolarInversorReal struct {
	ID             int    `gorm:"column:id;primaryKey"`
	LocalColetaID  *int   `gorm:"column:local_coleta_id"`
	NumeroDiagrama *int   `gorm:"column:numero_diagrama"`
	Nome           string `gorm:"column:nome"`
	Arranjos       string `gorm:"column:arranjos"`
	Descricao      string `gorm:"column:descricao"`
}

func (SolarInversorReal) TableName() string {
	return "inversores"
}

type SolarColetor struct {
	ID                      int        `gorm:"column:id;primaryKey"`
	DataPointNome           string     `gorm:"column:dataPointNome"`
	DataPointID             *int       `gorm:"column:dataPointId"`
	Menu                    string     `gorm:"column:menu"`
	Nome                    string     `gorm:"column:nome"`
	Descricao               string     `gorm:"column:descricao"`
	Tipo                    *int       `gorm:"column:tipo"`
	Status                  *int       `gorm:"column:status"`
	Prefixo                 string     `gorm:"column:prefixo"`
	Sufixo                  string     `gorm:"column:sufixo"`
	UltimaData              *int64     `gorm:"column:ultima_data"`
	UltimoValor             *float64   `gorm:"column:ultimo_valor"`
	ValorInicial            *float64   `gorm:"column:valor_inicial"`
	Referencia              *float64   `gorm:"column:referencia"`
	MultiplicadorReferencia *float64   `gorm:"column:multiplicador_referencia"`
	NomeReferencia          string     `gorm:"column:nome_referencia"`
	Multiplicador           *float64   `gorm:"column:multiplicador"`
	Acumulador              *int       `gorm:"column:acumulador"`
	ZeraAnoite              *int       `gorm:"column:zera_anoite"`
	Periodo                 *int       `gorm:"column:periodo"`
	LocalColetaID           *int       `gorm:"column:local_coleta_id"`
	Created                 *time.Time `gorm:"column:created"`
	Modified                *time.Time `gorm:"column:modified"`
	Minimo                  *float64   `gorm:"column:minimo"`
	Agrupar                 *int       `gorm:"column:agrupar"`
	ColetorID               *int       `gorm:"column:coletor_id"`
	Diario                  string     `gorm:"column:diario"`
	Mensal                  string     `gorm:"column:mensal"`
	Anual                   string     `gorm:"column:anual"`
	Total                   string     `gorm:"column:total"`
	RefDiario               string     `gorm:"column:ref_diario"`
	RefMensal               string     `gorm:"column:ref_mensal"`
	RefAnual                string     `gorm:"column:ref_anual"`
	RefTotal                string     `gorm:"column:ref_total"`
	NumeroDiagrama          *int       `gorm:"column:numero_diagrama"`
	OrdemDiagrama           *int       `gorm:"column:ordem_diagrama"`
	PrimeiraData            *int64     `gorm:"column:primeira_data"`
	ValorUltimaColeta       *float64   `gorm:"column:valor_ultima_coleta"`
	ColetorIDHist           *int       `gorm:"column:coletor_id_hist"`
}

func (SolarColetor) TableName() string {
	return "coletores"
}

type SolarColeta struct {
	ID        int      `gorm:"column:id;primaryKey"`
	ColetorID *int     `gorm:"column:coletor_id"`
	Data      *int64   `gorm:"column:data"`
	Maximo    *float64 `gorm:"column:maximo"`
	Tipo      *int     `gorm:"column:tipo"`
}

func (SolarColeta) TableName() string {
	return "coletas"
}

type SolarColetorVirtual struct {
	ID                      int        `gorm:"column:id;primaryKey"`
	Menu                    string     `gorm:"column:menu"`
	Nome                    string     `gorm:"column:nome"`
	Descricao               string     `gorm:"column:descricao"`
	Tipo                    *int       `gorm:"column:tipo"`
	Status                  *int       `gorm:"column:status"`
	Prefixo                 string     `gorm:"column:prefixo"`
	Sufixo                  string     `gorm:"column:sufixo"`
	UltmaData               *int64     `gorm:"column:ultma_data"`
	UltimoValor             *float64   `gorm:"column:ultimo_valor"`
	Referencia              *float64   `gorm:"column:referencia"`
	Multiplicador           *float64   `gorm:"column:multiplicador"`
	Acumulador              *int       `gorm:"column:acumulador"`
	ZeraAnoite              *int       `gorm:"column:zera_anoite"`
	Periodo                 *int       `gorm:"column:periodo"`
	LocalColetaID           *int       `gorm:"column:local_coleta_id"`
	Created                 *time.Time `gorm:"column:created"`
	Modified                *time.Time `gorm:"column:modified"`
	Minimo                  *float64   `gorm:"column:minimo"`
	MultiplicadorReferencia *float64   `gorm:"column:multiplicador_referencia"`
	NomeReferencia          string     `gorm:"column:nome_referencia"`
	ValorInicial            *float64   `gorm:"column:valor_inicial"`
	Calculo                 string     `gorm:"column:calculo"`
	Diario                  string     `gorm:"column:diario"`
	Mensal                  string     `gorm:"column:mensal"`
	Anual                   string     `gorm:"column:anual"`
	Total                   string     `gorm:"column:total"`
	RefDiario               string     `gorm:"column:ref_diario"`
	RefMensal               string     `gorm:"column:ref_mensal"`
	RefAnual                string     `gorm:"column:ref_anual"`
	RefTotal                string     `gorm:"column:ref_total"`
	Cliente                 string     `gorm:"column:cliente"`
	NumeroCliente           string     `gorm:"column:numero_cliente"`
	LocalGeracaoID          *int       `gorm:"column:local_geracao_id"`
	PaginaID                *int       `gorm:"column:pagina_id"`
}

func (SolarColetorVirtual) TableName() string {
	return "coletores_virtuais"
}

type SolarColetaVirtual struct {
	ID                   int        `gorm:"column:id;primaryKey"`
	ColetorVirtualID     *int       `gorm:"column:coletor_virtual_id"`
	Data                 *int64     `gorm:"column:data"`
	Valor                *float64   `gorm:"column:valor"`
	EconomiaHFP          *float64   `gorm:"column:economia_hfp"`
	EconomiaHP           *float64   `gorm:"column:economia_hp"`
	PercInjetado         *float64   `gorm:"column:perc_injetado"`
	DescontoHFP          *float64   `gorm:"column:desconto_hfp"`
	DescontoHP           *float64   `gorm:"column:desconto_hp"`
	ConsumoHFP           *float64   `gorm:"column:consumo_hfp"`
	ConsumoHP            *float64   `gorm:"column:consumo_hp"`
	InjetadoHFP          *float64   `gorm:"column:injetado_hfp"`
	InjetadoHP           *float64   `gorm:"column:injetado_hp"`
	Created              *time.Time `gorm:"column:created"`
	Modified             *time.Time `gorm:"column:modified"`
	ValorRef             *float64   `gorm:"column:valor_ref"`
	DeficitDemanda       *float64   `gorm:"column:deficit_demanda"`
	DemandaUnicoKW       *float64   `gorm:"column:demanda_unico_kw"`
	DemandaUnicoValor    *float64   `gorm:"column:demanda_unico_valor"`
	DemandaSemICMSKW     *float64   `gorm:"column:demanda_sem_icms_kw"`
	DemandaSemICMSValor  *float64   `gorm:"column:demanda_sem_icms_valor"`
	Demanda              *float64   `gorm:"column:demanda"`
	DemandaAnterior      *float64   `gorm:"column:demanda_anterior"`
	EconomiaHFPVerde     *float64   `gorm:"column:economia_hfp_verde"`
	EconomiaHPVerde      *float64   `gorm:"column:economia_hp_verde"`
	EconomiaHFPAmarela   *float64   `gorm:"column:economia_hfp_amarela"`
	EconomiaHPAmarela    *float64   `gorm:"column:economia_hp_amarela"`
	EconomiaHFPVermelha  *float64   `gorm:"column:economia_hfp_vermelha"`
	EconomiaHPVermelha   *float64   `gorm:"column:economia_hp_vermelha"`
	ConsumoHFPVerde      *float64   `gorm:"column:consumo_hfp_verde"`
	ConsumoHFPAmarela    *float64   `gorm:"column:consumo_hfp_amarela"`
	ConsumoHFPVermelha   *float64   `gorm:"column:consumo_hfp_vermelha"`
	ConsumoHPVerde       *float64   `gorm:"column:consumo_hp_verde"`
	ConsumoHPAmarela     *float64   `gorm:"column:consumo_hp_amarela"`
	ConsumoHPVermelha    *float64   `gorm:"column:consumo_hp_vermelha"`
	SaldoHFP             *float64   `gorm:"column:saldo_hfp"`
	SaldoHP              *float64   `gorm:"column:saldo_hp"`
	DisponibilidadeKW    *float64   `gorm:"column:disponibilidade_kw"`
	DisponibilidadeValor *float64   `gorm:"column:disponibilidade_valor"`
	LogEmail             string     `gorm:"column:log_email"`
}

func (SolarColetaVirtual) TableName() string {
	return "coletas_virtuais"
}

type SolarClima struct {
	ID            int        `gorm:"column:id;primaryKey"`
	Data          *int64     `gorm:"column:data"`
	Clima         string     `gorm:"column:clima"`
	Icon          string     `gorm:"column:icon"`
	JSON          string     `gorm:"column:json"`
	LocalColetaID *int       `gorm:"column:local_coleta_id"`
	Created       *time.Time `gorm:"column:created"`
	Modified      *time.Time `gorm:"column:modified"`
	DataRef       *int64     `gorm:"column:data_ref"`
}

func (SolarClima) TableName() string {
	return "climas"
}
