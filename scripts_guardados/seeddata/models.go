package seeddata

import "time"

type seedUsuario struct {
	ID           int        `gorm:"column:id;primaryKey"`
	Nome         string     `gorm:"column:nome"`
	Usuario      string     `gorm:"column:usuario"`
	Tipo         *int       `gorm:"column:tipo"`
	EmpresaID    *int       `gorm:"column:empresa_id"`
	Email        string     `gorm:"column:email"`
	Senha        string     `gorm:"column:senha"`
	Status       *int       `gorm:"column:status"`
	Created      *time.Time `gorm:"column:created"`
	Modified     *time.Time `gorm:"column:modified"`
	Skin         string     `gorm:"column:skin"`
	AlterarSenha *int       `gorm:"column:alterar_senha"`
	Colunas      *int       `gorm:"column:colunas"`
}

func (seedUsuario) TableName() string {
	return "usuarios"
}

type seedTipoAnexo struct {
	ID        int        `gorm:"column:id;primaryKey"`
	Nome      string     `gorm:"column:nome"`
	Ordem     *int       `gorm:"column:ordem"`
	Descricao string     `gorm:"column:descricao"`
	Created   *time.Time `gorm:"column:created"`
	Modified  *time.Time `gorm:"column:modified"`
}

func (seedTipoAnexo) TableName() string {
	return "tipos_anexos"
}

type seedUnidade struct {
	ID            int    `gorm:"column:id;primaryKey"`
	Nome          string `gorm:"column:nome"`
	CasasDecimais *int   `gorm:"column:casas_decimais"`
}

func (seedUnidade) TableName() string {
	return "unidades"
}

type seedTipoManutencao struct {
	ID        int        `gorm:"column:id;primaryKey"`
	Nome      string     `gorm:"column:nome"`
	Descricao string     `gorm:"column:descricao"`
	Tipo      *int       `gorm:"column:tipo"`
	Ordem     *int       `gorm:"column:ordem"`
	Created   *time.Time `gorm:"column:created"`
	Modified  *time.Time `gorm:"column:modified"`
}

func (seedTipoManutencao) TableName() string {
	return "tipos_manutencoes"
}

type seedCategoriaManutencao struct {
	ID        int        `gorm:"column:id;primaryKey"`
	Nome      string     `gorm:"column:nome"`
	Descricao string     `gorm:"column:descricao"`
	Tipo      *int       `gorm:"column:tipo"`
	Ordem     *int       `gorm:"column:ordem"`
	Created   *time.Time `gorm:"column:created"`
	Modified  *time.Time `gorm:"column:modified"`
}

func (seedCategoriaManutencao) TableName() string {
	return "categorias_manutencoes"
}

type seedCausaManutencao struct {
	ID        int        `gorm:"column:id;primaryKey"`
	Nome      string     `gorm:"column:nome"`
	Descricao string     `gorm:"column:descricao"`
	Tipo      *int       `gorm:"column:tipo"`
	Ordem     *int       `gorm:"column:ordem"`
	Created   *time.Time `gorm:"column:created"`
	Modified  *time.Time `gorm:"column:modified"`
}

func (seedCausaManutencao) TableName() string {
	return "causas_manutencoes"
}

type seedAcaoManutencao struct {
	ID        int        `gorm:"column:id;primaryKey"`
	Nome      string     `gorm:"column:nome"`
	Descricao string     `gorm:"column:descricao"`
	Ordem     *int       `gorm:"column:ordem"`
	Created   *time.Time `gorm:"column:created"`
	Modified  *time.Time `gorm:"column:modified"`
}

func (seedAcaoManutencao) TableName() string {
	return "acoes_manutencoes"
}

type seedTipoCategoriaManutencao struct {
	ID                    int  `gorm:"column:id;primaryKey"`
	TipoManutencaoID      *int `gorm:"column:tipo_manutencao_id"`
	CategoriaManutencaoID *int `gorm:"column:categoria_manutencao_id"`
}

func (seedTipoCategoriaManutencao) TableName() string {
	return "tipos_categorias_manutencoes"
}

type seedCategoriaCausaManutencao struct {
	ID                    int  `gorm:"column:id;primaryKey"`
	CategoriaManutencaoID *int `gorm:"column:categoria_manutencao_id"`
	CausaManutencaoID     *int `gorm:"column:causa_manutencao_id"`
}

func (seedCategoriaCausaManutencao) TableName() string {
	return "categorias_causas_manutencoes"
}

type seedCausaAcaoManutencao struct {
	ID                int  `gorm:"column:id;primaryKey"`
	CausaManutencaoID *int `gorm:"column:causa_manutencao_id"`
	AcaoManutencaoID  *int `gorm:"column:acao_manutencao_id"`
}

func (seedCausaAcaoManutencao) TableName() string {
	return "causas_acoes_manutencoes"
}

type seedDataPoint struct {
	ID             string     `gorm:"column:id;primaryKey"`
	DataPointID    *int       `gorm:"column:dataPointId"`
	DataPointNome  string     `gorm:"column:dataPointNome"`
	DataSourceNome string     `gorm:"column:dataSourseNome"`
	Created        *time.Time `gorm:"column:created"`
	Modified       *time.Time `gorm:"column:modified"`
}

func (seedDataPoint) TableName() string {
	return "datapoints"
}

type seedDadosGrafico struct {
	ID        string     `gorm:"column:id;primaryKey"`
	Small     string     `gorm:"column:small"`
	Tipo      string     `gorm:"column:tipo"`
	SmallTipo string     `gorm:"column:small_tipo"`
	Modified  *time.Time `gorm:"column:modified"`
	Created   *time.Time `gorm:"column:created"`
}

func (seedDadosGrafico) TableName() string {
	return "dados_graficos"
}

type seedColetorRelacao struct {
	ID              int      `gorm:"column:id;primaryKey"`
	ColetorMasterID *int     `gorm:"column:coletor_master_id"`
	ColetorID       *int     `gorm:"column:coletor_id"`
	Cor             string   `gorm:"column:cor"`
	Nome            string   `gorm:"column:nome"`
	Ordem           *int     `gorm:"column:ordem"`
	Maximo          *float64 `gorm:"column:maximo"`
}

func (seedColetorRelacao) TableName() string {
	return "coletores_relacoes"
}

type seedColetorRelacaoVirtual struct {
	ID               int    `gorm:"column:id;primaryKey"`
	ColetorID        *int   `gorm:"column:coletor_id"`
	ColetorVirtualID *int   `gorm:"column:coletor_virtual_id"`
	Cor              string `gorm:"column:cor"`
	Ordem            *int   `gorm:"column:ordem"`
}

func (seedColetorRelacaoVirtual) TableName() string {
	return "coletores_relacoes_virtuais"
}

type seedColetorVirtualRelacao struct {
	ID                  int    `gorm:"column:id;primaryKey"`
	ColetorVirtualRelID *int   `gorm:"column:coletor_virtual_rel_id"`
	ColetorVirtualID    *int   `gorm:"column:coletor_virtual_id"`
	Cor                 string `gorm:"column:cor"`
	Ordem               *int   `gorm:"column:ordem"`
}

func (seedColetorVirtualRelacao) TableName() string {
	return "coletores_virtuais_relacoes"
}

type seedColeta struct {
	ID        int      `gorm:"column:id;primaryKey"`
	ColetorID *int     `gorm:"column:coletor_id"`
	Data      *int64   `gorm:"column:data"`
	Maximo    *float64 `gorm:"column:maximo"`
	Tipo      *int     `gorm:"column:tipo"`
}

func (seedColeta) TableName() string {
	return "coletas"
}

type seedMedidor struct {
	ID                int        `gorm:"column:id;primaryKey"`
	Nome              string     `gorm:"column:nome"`
	DemandaContratada *float64   `gorm:"column:demanda_contratada"`
	UltimaData        *int64     `gorm:"column:ultima_data"`
	ConstanteKW       *float64   `gorm:"column:constante_kw"`
	ConstanteKWH      *float64   `gorm:"column:constante_kwh"`
	PACPID            *int       `gorm:"column:pacp_id"`
	PACID             *int       `gorm:"column:pac_id"`
	PAIPID            *int       `gorm:"column:paip_id"`
	PAIID             *int       `gorm:"column:pai_id"`
	DAPID             *int       `gorm:"column:dap_id"`
	DAID              *int       `gorm:"column:da_id"`
	EAPID             *int       `gorm:"column:eap_id"`
	EAID              *int       `gorm:"column:ea_id"`
	Tipo              *int       `gorm:"column:tipo"`
	Status            *int       `gorm:"column:status"`
	LocalColetaID     *int       `gorm:"column:local_coleta_id"`
	Created           *time.Time `gorm:"column:created"`
	Modified          *time.Time `gorm:"column:modified"`
}

func (seedMedidor) TableName() string {
	return "medidores"
}

type seedLeitura struct {
	ID             int        `gorm:"column:id;primaryKey"`
	MedidorID      *int       `gorm:"column:medidor_id"`
	Data           *int64     `gorm:"column:data"`
	Bits           *int       `gorm:"column:bits"`
	EnergiaAtiva   *int       `gorm:"column:energia_ativa"`
	EnergiaReativa *int       `gorm:"column:energia_reativa"`
	Dia            *int       `gorm:"column:dia"`
	Mes            *int       `gorm:"column:mes"`
	Ano            *int       `gorm:"column:ano"`
	Hora           *int       `gorm:"column:hora"`
	Minuto         *int       `gorm:"column:minuto"`
	Created        *time.Time `gorm:"column:created"`
	Modified       *time.Time `gorm:"column:modified"`
}

func (seedLeitura) TableName() string {
	return "leituras"
}

type seedPagina struct {
	ID                   int        `gorm:"column:id;primaryKey"`
	Tipo                 *int       `gorm:"column:tipo"`
	Titulo               string     `gorm:"column:titulo"`
	Small                string     `gorm:"column:small"`
	Nome                 string     `gorm:"column:nome"`
	Menu                 string     `gorm:"column:menu"`
	URL                  string     `gorm:"column:url"`
	Atualizar            *int       `gorm:"column:atualizar"`
	Created              *time.Time `gorm:"column:created"`
	Modified             *time.Time `gorm:"column:modified"`
	Descricao            string     `gorm:"column:descricao"`
	ColetorID            *int       `gorm:"column:coletor_id"`
	ColetorVirtualID     *int       `gorm:"column:coletor_virtual_id"`
	LocalColetaID        *int       `gorm:"column:local_coleta_id"`
	Cliente              string     `gorm:"column:cliente"`
	NumeroCliente        string     `gorm:"column:numero_cliente"`
	EventoID             *int       `gorm:"column:evento_id"`
	Cabecalho            string     `gorm:"column:cabecalho"`
	Cor                  string     `gorm:"column:cor"`
	Cor1                 string     `gorm:"column:cor1"`
	Cor2                 string     `gorm:"column:cor2"`
	Cor3                 string     `gorm:"column:cor3"`
	Cor4                 string     `gorm:"column:cor4"`
	Cor5                 string     `gorm:"column:cor5"`
	Cor6                 string     `gorm:"column:cor6"`
	Cor7                 string     `gorm:"column:cor7"`
	Email                string     `gorm:"column:email"`
	Assunto              string     `gorm:"column:assunto"`
	Conteudo             string     `gorm:"column:conteudo"`
	ColetorInstantaneoID *int       `gorm:"column:coletor_instantaneo_id"`
}

func (seedPagina) TableName() string {
	return "paginas"
}

type seedGrupo struct {
	ID       int        `gorm:"column:id;primaryKey"`
	Menu     string     `gorm:"column:menu"`
	Titulo   string     `gorm:"column:titulo"`
	Small    string     `gorm:"column:small"`
	Ordem    *int       `gorm:"column:ordem"`
	Coluna1  *int       `gorm:"column:coluna1"`
	Coluna2  *int       `gorm:"column:coluna2"`
	Coluna3  *int       `gorm:"column:coluna3"`
	Coluna4  *int       `gorm:"column:coluna4"`
	PaginaID *int       `gorm:"column:pagina_id"`
	Created  *time.Time `gorm:"column:created"`
	Modified *time.Time `gorm:"column:modified"`
	Imprime  *int       `gorm:"column:imprime"`
}

func (seedGrupo) TableName() string {
	return "grupos"
}

type seedGrafico struct {
	ID               int        `gorm:"column:id;primaryKey"`
	Ordem            *int       `gorm:"column:ordem"`
	Coluna           *int       `gorm:"column:coluna"`
	Tipo             *int       `gorm:"column:tipo"`
	PaginaID         *int       `gorm:"column:pagina_id"`
	GrupoID          *int       `gorm:"column:grupo_id"`
	ColetorID        *int       `gorm:"column:coletor_id"`
	ColetorVirtualID *int       `gorm:"column:coletor_virtual_id"`
	Created          *time.Time `gorm:"column:created"`
	Modified         *time.Time `gorm:"column:modified"`
	Nome             string     `gorm:"column:nome"`
	LocalColetaID    *int       `gorm:"column:local_coleta_id"`
	Legenda          string     `gorm:"column:legenda"`
	MedidorID        *int       `gorm:"column:medidor_id"`
	Imprime          *int       `gorm:"column:imprime"`
	EventoID         *int       `gorm:"column:evento_id"`
}

func (seedGrafico) TableName() string {
	return "graficos"
}

type seedEvento struct {
	ID                    int        `gorm:"column:id;primaryKey"`
	ColetorID             *int       `gorm:"column:coletor_id"`
	ColetorVirtualID      *int       `gorm:"column:coletor_virtual_id"`
	Nome                  string     `gorm:"column:nome"`
	Status                *int       `gorm:"column:status"`
	Tipo                  *int       `gorm:"column:tipo"`
	Offset                *int       `gorm:"column:offset"`
	ContOffset            *int       `gorm:"column:cont_offset"`
	Minimo                *float64   `gorm:"column:minimo"`
	Maximo                *float64   `gorm:"column:maximo"`
	Email                 string     `gorm:"column:email"`
	Inicio                string     `gorm:"column:inicio"`
	Fim                   string     `gorm:"column:fim"`
	Created               *time.Time `gorm:"column:created"`
	Modified              *time.Time `gorm:"column:modified"`
	Menu                  string     `gorm:"column:menu"`
	PrioridadeComunicacao *int       `gorm:"column:prioridade_comunicacao"`
	PrioridadeParametro   *int       `gorm:"column:prioridade_parametro"`
	LocalColetaID         *int       `gorm:"column:local_coleta_id"`
	NumeroDiagrama        *int       `gorm:"column:numero_diagrama"`
}

func (seedEvento) TableName() string {
	return "eventos"
}

type seedEventoRelacao struct {
	EventoPaiID   *int `gorm:"column:evento_pai_id"`
	EventoFilhoID *int `gorm:"column:evento_filho_id"`
}

func (seedEventoRelacao) TableName() string {
	return "eventos_relacoes"
}

type seedAlarme struct {
	ID                    int      `gorm:"column:id;primaryKey"`
	EventoID              *int     `gorm:"column:evento_id"`
	Status                *int     `gorm:"column:status"`
	Valor                 *float64 `gorm:"column:valor"`
	Minimo                *float64 `gorm:"column:minimo"`
	Maximo                *float64 `gorm:"column:maximo"`
	Inicio                *int64   `gorm:"column:inicio"`
	Fim                   *int64   `gorm:"column:fim"`
	Reconhecido           *int64   `gorm:"column:reconhecido"`
	Referencia            *float64 `gorm:"column:referencia"`
	Usuario               string   `gorm:"column:usuario"`
	Descricao             string   `gorm:"column:descricao"`
	CategoriaManutencaoID *int     `gorm:"column:categoria_manutencao_id"`
	TipoManutencaoID      *int     `gorm:"column:tipo_manutencao_id"`
	CausaManutencaoID     *int     `gorm:"column:causa_manutencao_id"`
	Lembrete              *int64   `gorm:"column:lembrete"`
	HorasContabilizadas   *int64   `gorm:"column:horas_contabilizadas"`
	Manual                *int     `gorm:"column:manual"`
}

func (seedAlarme) TableName() string {
	return "alarmes"
}

type seedReferencia struct {
	ID               int        `gorm:"column:id;primaryKey"`
	ColetorID        *int       `gorm:"column:coletor_id"`
	ColetorVirtualID *int       `gorm:"column:coletor_virtual_id"`
	Data             *int64     `gorm:"column:data"`
	Valor            *float64   `gorm:"column:valor"`
	Tipo             *int       `gorm:"column:tipo"`
	Inicio           *int64     `gorm:"column:inicio"`
	Fim              *int64     `gorm:"column:fim"`
	Created          *time.Time `gorm:"column:created"`
	Modified         *time.Time `gorm:"column:modified"`
}

func (seedReferencia) TableName() string {
	return "referencias"
}

type seedManutencao struct {
	ID                    int        `gorm:"column:id;primaryKey"`
	Nome                  string     `gorm:"column:nome"`
	Responsavel           string     `gorm:"column:responsavel"`
	Descricao             string     `gorm:"column:descricao"`
	CategoriaManutencaoID *int       `gorm:"column:categoria_manutencao_id"`
	TipoManutencaoID      *int       `gorm:"column:tipo_manutencao_id"`
	AcaoManutencaoID      *int       `gorm:"column:acao_manutencao_id"`
	LocalColetaID         *int       `gorm:"column:local_coleta_id"`
	Created               *time.Time `gorm:"column:created"`
	Modified              *time.Time `gorm:"column:modified"`
	CausaManutencaoID     *int       `gorm:"column:causa_manutencao_id"`
	Status                *int       `gorm:"column:status"`
	Observacao            string     `gorm:"column:observacao"`
	UsuarioID             *int       `gorm:"column:usuario_id"`
	Inicio                *time.Time `gorm:"column:inicio"`
	Fim                   *time.Time `gorm:"column:fim"`
}

func (seedManutencao) TableName() string {
	return "manutencoes"
}

type seedValorManutencao struct {
	ID           int        `gorm:"column:id;primaryKey"`
	Nome         string     `gorm:"column:nome"`
	Descricao    string     `gorm:"column:descricao"`
	ManutencaoID *int       `gorm:"column:manutencao_id"`
	Valor        *float64   `gorm:"column:valor"`
	Quantidade   *float64   `gorm:"column:quantidade"`
	Created      *time.Time `gorm:"column:created"`
	Modified     *time.Time `gorm:"column:modified"`
	UnidadeID    *int       `gorm:"column:unidade_id"`
	UsuarioID    *int       `gorm:"column:usuario_id"`
}

func (seedValorManutencao) TableName() string {
	return "valores_manutencoes"
}

type seedAnexo struct {
	ID           int        `gorm:"column:id;primaryKey"`
	Nome         string     `gorm:"column:nome"`
	URL          string     `gorm:"column:url"`
	ManutencaoID *int       `gorm:"column:manutencao_id"`
	TipoAnexoID  *int       `gorm:"column:tipo_anexo_id"`
	UsuarioID    *int       `gorm:"column:usuario_id"`
	Created      *time.Time `gorm:"column:created"`
	Modified     *time.Time `gorm:"column:modified"`
}

func (seedAnexo) TableName() string {
	return "anexos"
}

type seedAnexoValorManutencao struct {
	ID                int        `gorm:"column:id;primaryKey"`
	AnexoID           *int       `gorm:"column:anexo_id"`
	ValorManutencaoID *int       `gorm:"column:valor_manutencao_id"`
	UsuarioID         *int       `gorm:"column:usuario_id"`
	Created           *time.Time `gorm:"column:created"`
	Modified          *time.Time `gorm:"column:modified"`
}

func (seedAnexoValorManutencao) TableName() string {
	return "anexos_valores_manutencoes"
}

type seedUsuarioColetorPermissao struct {
	ID          int        `gorm:"column:id;primaryKey"`
	UsuarioID   *int       `gorm:"column:usuario_id"`
	ColetorID   *int       `gorm:"column:coletor_id"`
	Ordem       *int       `gorm:"column:ordem"`
	OrdemResumo *int       `gorm:"column:ordem_resumo"`
	OrdemDiario *int       `gorm:"column:ordem_diario"`
	OrdemMensal *int       `gorm:"column:ordem_mensal"`
	OrdemAnual  *int       `gorm:"column:ordem_anual"`
	OrdemTotal  *int       `gorm:"column:ordem_total"`
	Agrupar     *int       `gorm:"column:agrupar"`
	Created     *time.Time `gorm:"column:created"`
	Modified    *time.Time `gorm:"column:modified"`
}

func (seedUsuarioColetorPermissao) TableName() string {
	return "usuarios_coletores_permissoes"
}

type seedUsuarioColetorVirtualPermissao struct {
	ID               int        `gorm:"column:id;primaryKey"`
	UsuarioID        *int       `gorm:"column:usuario_id"`
	ColetorVirtualID *int       `gorm:"column:coletor_virtual_id"`
	Ordem            *int       `gorm:"column:ordem"`
	OrdemResumo      *int       `gorm:"column:ordem_resumo"`
	OrdemDiario      *int       `gorm:"column:ordem_diario"`
	OrdemMensal      *int       `gorm:"column:ordem_mensal"`
	OrdemAnual       *int       `gorm:"column:ordem_anual"`
	OrdemTotal       *int       `gorm:"column:ordem_total"`
	Created          *time.Time `gorm:"column:created"`
	Modified         *time.Time `gorm:"column:modified"`
}

func (seedUsuarioColetorVirtualPermissao) TableName() string {
	return "usuarios_coletores_virtuais_permissoes"
}

type seedUsuarioPaginaPermissao struct {
	ID        int        `gorm:"column:id;primaryKey"`
	UsuarioID *int       `gorm:"column:usuario_id"`
	PaginaID  *int       `gorm:"column:pagina_id"`
	Editar    *int       `gorm:"column:editar"`
	Created   *time.Time `gorm:"column:created"`
	Modified  *time.Time `gorm:"column:modified"`
}

func (seedUsuarioPaginaPermissao) TableName() string {
	return "usuarios_paginas_permissoes"
}
