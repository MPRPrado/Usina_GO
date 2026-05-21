package seeddata

import (
	"GoUsina/models"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

const defaultMonths = 60

type Config struct {
	Label  string
	Months int
	Now    time.Time
}

type usuarioSeed struct {
	Nome      string
	Usuario   string
	Email     string
	Senha     string
	Tipo      int
	NomeUsina string
}

type coletorSeed struct {
	Nome        string
	Localizacao string
	Peso        float64
}

type instituicaoSeed struct {
	Nome              string
	NumeroCliente     string
	FatorGeracao      float64
	PercentualCliente float64
	ConsumoBase       float64
	FaturaBase        float64
	SaldoSempreZero   bool
}

type usinaSeed struct {
	Menu         string
	Nome         string
	Descricao    string
	Cidade       string
	Latitude     string
	Longitude    string
	BaseGeracao  float64
	Coletores    []coletorSeed
	Instituicoes []instituicaoSeed
}

type catalogo struct {
	TiposAnexos map[string]seedTipoAnexo
	Unidades    map[string]seedUnidade
	Tipos       map[string]seedTipoManutencao
	Categorias  map[string]seedCategoriaManutencao
	Causas      map[string]seedCausaManutencao
	Acoes       map[string]seedAcaoManutencao
}

func Run(db *gorm.DB, cfg Config) error {
	if cfg.Months <= 0 {
		cfg.Months = monthsFromEnv()
	}
	if cfg.Months <= 0 {
		cfg.Months = defaultMonths
	}
	if cfg.Now.IsZero() {
		cfg.Now = time.Now()
	}
	if cfg.Label == "" {
		cfg.Label = "seed"
	}

	db = db.Session(&gorm.Session{Logger: logger.Default.LogMode(logger.Silent)})

	catalogos, err := seedCatalogos(db, cfg.Now)
	if err != nil {
		return err
	}

	empresa, err := garantirEmpresa(db, cfg.Now)
	if err != nil {
		return err
	}

	usinas := buildUsinas()
	locaisPorNome := make(map[string]models.SolarLocalColeta, len(usinas))
	for _, usina := range usinas {
		local, err := garantirLocalColeta(db, empresa.ID, usina, cfg.Now)
		if err != nil {
			return err
		}
		locaisPorNome[usina.Nome] = local
	}

	usuarios, err := garantirUsuarios(db, empresa.ID, locaisPorNome, cfg.Now)
	if err != nil {
		return err
	}

	admin := usuarios["admin"]
	operadores := map[string]seedUsuario{}
	for key, usuario := range usuarios {
		if key == "admin" || key == "ceden" {
			continue
		}
		operadores[key] = usuario
	}

	for _, usina := range usinas {
		local := locaisPorNome[usina.Nome]
		coletores, err := garantirColetores(db, local.ID, usina.Coletores, cfg.Now)
		if err != nil {
			return err
		}
		if err := garantirInversores(db, local.ID, usina.Coletores); err != nil {
			return err
		}
		virtuais, err := garantirColetoresVirtuais(db, local.ID, usina.Instituicoes, cfg.Now)
		if err != nil {
			return err
		}
		if err := garantirDataPoints(db, coletores, virtuais, cfg.Now); err != nil {
			return err
		}
		if err := garantirRelacoesColetores(db, coletores, virtuais); err != nil {
			return err
		}
		medidores, err := garantirMedidores(db, local.ID, usina, coletores, cfg.Now)
		if err != nil {
			return err
		}
		paginas, err := garantirPaginasGruposGraficos(db, local, usina, coletores, virtuais, medidores, cfg.Now)
		if err != nil {
			return err
		}
		if err := gerarColetas(db, local.ID, usina, coletores, cfg.Months); err != nil {
			return err
		}
		if err := gerarColetasVirtuais(db, local.ID, usina, virtuais, usina.Instituicoes, cfg.Months); err != nil {
			return err
		}
		if err := gerarClimas(db, local.ID, cfg.Months, cfg.Now); err != nil {
			return err
		}
		if err := gerarLeituras(db, medidores, cfg.Months, cfg.Now); err != nil {
			return err
		}
		if err := gerarReferencias(db, coletores, virtuais, usina, cfg.Months, cfg.Now); err != nil {
			return err
		}
		eventos, err := garantirEventos(db, local, coletores, virtuais, cfg.Now)
		if err != nil {
			return err
		}
		if err := gerarAlarmes(db, eventos, catalogos, admin, cfg.Now); err != nil {
			return err
		}
		if err := garantirManutencoes(db, local, admin, catalogos, cfg.Now); err != nil {
			return err
		}

		operadorKey := operadorKeyByUsina(usina.Nome)
		if operador, ok := operadores[operadorKey]; ok {
			if err := garantirPermissoesVisuais(db, operador, local, coletores, virtuais, paginas, cfg.Now); err != nil {
				return err
			}
		}
	}

	fmt.Printf("%s concluido: %d usinas, %d usuarios e %d meses de historico populados.\n", cfg.Label, len(usinas), len(usuarios), cfg.Months)
	return nil
}

func monthsFromEnv() int {
	raw := strings.TrimSpace(os.Getenv("SEED_MONTHS"))
	if raw == "" {
		return 0
	}
	value, err := strconv.Atoi(raw)
	if err != nil {
		return 0
	}
	return value
}

func round(value float64) float64 {
	return math.Round(value*100) / 100
}

func monthStart(date time.Time) time.Time {
	return time.Date(date.Year(), date.Month(), 1, 0, 0, 0, 0, time.Local)
}

func daysInMonth(date time.Time) int {
	return time.Date(date.Year(), date.Month()+1, 0, 0, 0, 0, 0, time.Local).Day()
}

func slug(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	replacer := strings.NewReplacer(
		" ", "-",
		"/", "-",
		"\\", "-",
		".", "-",
		",", "-",
		"(", "",
		")", "",
		"ã", "a",
		"á", "a",
		"à", "a",
		"â", "a",
		"é", "e",
		"ê", "e",
		"í", "i",
		"ó", "o",
		"ô", "o",
		"õ", "o",
		"ú", "u",
		"ç", "c",
	)
	return replacer.Replace(value)
}

func intPtr(value int) *int              { return &value }
func int64Ptr(value int64) *int64        { return &value }
func float64Ptr(value float64) *float64  { return &value }
func boolPtr(value bool) *bool           { return &value }
func stringPtrValue(value string) string { return value }

func buildUsinas() []usinaSeed {
	base := []usinaSeed{
		{
			Menu:        "usina-padre-furusawa",
			Nome:        "Usina Solar Padre Furusawa",
			Descricao:   "Usina principal de demonstracao da rede CEDEN",
			Cidade:      "Lavras",
			Latitude:    "-21.2456",
			Longitude:   "-44.9998",
			BaseGeracao: 73455,
			Coletores: buildColetores("PF", []string{
				"Setor Sudeste", "Setor Sul", "Subestacao Central", "Setor Leste",
				"Setor Oeste", "Patio Tecnico", "Ala Norte", "Cobertura B",
			}),
			Instituicoes: []instituicaoSeed{
				{Nome: "ETE FMC", NumeroCliente: "3009019823", FatorGeracao: 0.02, PercentualCliente: 0, ConsumoBase: 8400, FaturaBase: 14567, SaldoSempreZero: true},
				{Nome: "CEDEN Administrativo", NumeroCliente: "3009017001", FatorGeracao: 0.07, PercentualCliente: 0, ConsumoBase: 12500, FaturaBase: 18240, SaldoSempreZero: true},
				{Nome: "Colegio Loyola", NumeroCliente: "3009006092", FatorGeracao: 0.18, PercentualCliente: 48.50, ConsumoBase: 61200, FaturaBase: 70150, SaldoSempreZero: false},
				{Nome: "Colegio dos Jesuitas", NumeroCliente: "3009011639", FatorGeracao: 0.13, PercentualCliente: 25.50, ConsumoBase: 54200, FaturaBase: 58120, SaldoSempreZero: false},
				{Nome: "Residencia Santa Clara", NumeroCliente: "3009011640", FatorGeracao: 0.09, PercentualCliente: 14.20, ConsumoBase: 29200, FaturaBase: 33840, SaldoSempreZero: false},
			},
		},
		{
			Menu:        "usina-teresina",
			Nome:        "Usina Teresina",
			Descricao:   "Usina exemplo para clientes do polo Teresina",
			Cidade:      "Teresina",
			Latitude:    "-5.0919",
			Longitude:   "-42.8034",
			BaseGeracao: 68120,
			Coletores: buildColetores("TER", []string{
				"Ala Norte", "Ala Oeste", "Ala Sul", "Patio Central",
				"Ala Leste", "Cobertura Clinica", "Subsolo", "Torre B",
			}),
			Instituicoes: []instituicaoSeed{
				{Nome: "Hospital Sao Lucas Teresina", NumeroCliente: "4001102201", FatorGeracao: 0.10, PercentualCliente: 18.75, ConsumoBase: 46300, FaturaBase: 59840, SaldoSempreZero: false},
				{Nome: "Faculdade Teresina", NumeroCliente: "4001102202", FatorGeracao: 0.12, PercentualCliente: 22.10, ConsumoBase: 38400, FaturaBase: 47260, SaldoSempreZero: false},
				{Nome: "Centro Empresarial Teresina", NumeroCliente: "4001102203", FatorGeracao: 0.08, PercentualCliente: 0, ConsumoBase: 18900, FaturaBase: 23610, SaldoSempreZero: true},
				{Nome: "Condominio Rio Poti", NumeroCliente: "4001102204", FatorGeracao: 0.07, PercentualCliente: 12.40, ConsumoBase: 24600, FaturaBase: 30100, SaldoSempreZero: false},
			},
		},
		{
			Menu:        "usina-bela-vista",
			Nome:        "Usina Bela Vista",
			Descricao:   "Usina exemplo para instituicoes da regiao Bela Vista",
			Cidade:      "Bela Vista de Minas",
			Latitude:    "-19.8305",
			Longitude:   "-43.0918",
			BaseGeracao: 59240,
			Coletores: buildColetores("BV", []string{
				"Patio Alto", "Patio Central", "Patio Sul", "Ala Escolar",
				"Reserva Tecnica", "Quadra Coberta", "Bloco A", "Bloco B",
			}),
			Instituicoes: []instituicaoSeed{
				{Nome: "Escola Bela Vista", NumeroCliente: "5002203301", FatorGeracao: 0.09, PercentualCliente: 16.40, ConsumoBase: 22400, FaturaBase: 27880, SaldoSempreZero: false},
				{Nome: "Condominio Bela Vista", NumeroCliente: "5002203302", FatorGeracao: 0.05, PercentualCliente: 0, ConsumoBase: 15750, FaturaBase: 19220, SaldoSempreZero: true},
				{Nome: "Instituto Bela Vista", NumeroCliente: "5002203303", FatorGeracao: 0.11, PercentualCliente: 20.90, ConsumoBase: 19860, FaturaBase: 24610, SaldoSempreZero: false},
				{Nome: "Mercado Bela Vista", NumeroCliente: "5002203304", FatorGeracao: 0.06, PercentualCliente: 10.10, ConsumoBase: 18320, FaturaBase: 21180, SaldoSempreZero: false},
			},
		},
		{
			Menu:        "usina-loyola",
			Nome:        "Usina Loyola",
			Descricao:   "Usina de apoio para campus educacional Loyola",
			Cidade:      "Belo Horizonte",
			Latitude:    "-19.9208",
			Longitude:   "-43.9386",
			BaseGeracao: 70510,
			Coletores: buildColetores("LOY", []string{
				"Predio Central", "Biblioteca", "Laboratorios", "Ginasio",
				"Cantina", "Bloco Azul", "Bloco Verde", "Estacionamento",
			}),
			Instituicoes: []instituicaoSeed{
				{Nome: "Campus Loyola", NumeroCliente: "6003304401", FatorGeracao: 0.16, PercentualCliente: 28.40, ConsumoBase: 49800, FaturaBase: 61230, SaldoSempreZero: false},
				{Nome: "Colegio Infantil Loyola", NumeroCliente: "6003304402", FatorGeracao: 0.08, PercentualCliente: 12.60, ConsumoBase: 15600, FaturaBase: 18840, SaldoSempreZero: false},
				{Nome: "Residencia Loyola", NumeroCliente: "6003304403", FatorGeracao: 0.04, PercentualCliente: 0, ConsumoBase: 11200, FaturaBase: 13920, SaldoSempreZero: true},
			},
		},
		{
			Menu:        "usina-serra-azul",
			Nome:        "Usina Serra Azul",
			Descricao:   "Usina de demonstracao para clientes industriais",
			Cidade:      "Betim",
			Latitude:    "-19.9675",
			Longitude:   "-44.1983",
			BaseGeracao: 84320,
			Coletores: buildColetores("SAZ", []string{
				"Galpao 1", "Galpao 2", "Galpao 3", "Patio de Cargas",
				"Torre Administrativa", "Bloco Fundicao", "Subestacao A", "Subestacao B",
			}),
			Instituicoes: []instituicaoSeed{
				{Nome: "Metalurgica Serra Azul", NumeroCliente: "7004405501", FatorGeracao: 0.19, PercentualCliente: 34.20, ConsumoBase: 68500, FaturaBase: 88900, SaldoSempreZero: false},
				{Nome: "Centro Logistico Serra Azul", NumeroCliente: "7004405502", FatorGeracao: 0.09, PercentualCliente: 12.00, ConsumoBase: 42100, FaturaBase: 50340, SaldoSempreZero: false},
				{Nome: "Escritorio Serra Azul", NumeroCliente: "7004405503", FatorGeracao: 0.04, PercentualCliente: 0, ConsumoBase: 9600, FaturaBase: 12210, SaldoSempreZero: true},
			},
		},
		{
			Menu:        "usina-santa-clara",
			Nome:        "Usina Santa Clara",
			Descricao:   "Usina de apoio para clientes de servicos e saude",
			Cidade:      "Divinopolis",
			Latitude:    "-20.1454",
			Longitude:   "-44.8914",
			BaseGeracao: 62410,
			Coletores: buildColetores("SCL", []string{
				"Bloco Clinico", "Bloco Cirurgico", "Predio Administrativo", "Laboratorio",
				"UTI", "Cobertura Norte", "Cobertura Sul", "Casa de Maquinas",
			}),
			Instituicoes: []instituicaoSeed{
				{Nome: "Hospital Santa Clara", NumeroCliente: "8005506601", FatorGeracao: 0.15, PercentualCliente: 26.70, ConsumoBase: 57200, FaturaBase: 72110, SaldoSempreZero: false},
				{Nome: "Clinica Santa Clara", NumeroCliente: "8005506602", FatorGeracao: 0.06, PercentualCliente: 8.90, ConsumoBase: 18100, FaturaBase: 22430, SaldoSempreZero: false},
				{Nome: "Farmacia Santa Clara", NumeroCliente: "8005506603", FatorGeracao: 0.03, PercentualCliente: 0, ConsumoBase: 8400, FaturaBase: 10120, SaldoSempreZero: true},
			},
		},
	}

	return base
}

func buildColetores(prefix string, locais []string) []coletorSeed {
	seeds := make([]coletorSeed, 0, len(locais))
	basePeso := 1 / float64(len(locais))
	for index, local := range locais {
		peso := basePeso + (float64((index%3)-1) * 0.015)
		seeds = append(seeds, coletorSeed{
			Nome:        fmt.Sprintf("%s-INV-%02d", prefix, index+1),
			Localizacao: local,
			Peso:        peso,
		})
	}
	return seeds
}

func garantirEmpresa(db *gorm.DB, now time.Time) (models.SolarEmpresa, error) {
	var empresa models.SolarEmpresa
	err := db.Where("nome = ?", "CEDEN").First(&empresa).Error
	if err == nil {
		empresa.Descricao = "Centro de Desenvolvimento e Negocios"
		empresa.Cidade = "Lavras"
		empresa.Modified = &now
		return empresa, db.Save(&empresa).Error
	}

	empresa = models.SolarEmpresa{
		Nome:      "CEDEN",
		Descricao: "Centro de Desenvolvimento e Negocios",
		Cidade:    "Lavras",
		Created:   &now,
		Modified:  &now,
	}
	return empresa, db.Create(&empresa).Error
}

func garantirUsuarios(db *gorm.DB, empresaID int, locaisPorNome map[string]models.SolarLocalColeta, now time.Time) (map[string]seedUsuario, error) {
	status := 1
	colunas := 4
	alterarSenha := 0
	usuarios := []usuarioSeed{
		{Nome: "Administrador Global", Usuario: "admin", Email: "admin@solar.local", Senha: "admin123", Tipo: 1},
		{Nome: "Administrador CEDEN", Usuario: "ceden", Email: "ceden@solar.local", Senha: "ceden123", Tipo: 1},
		{Nome: "Operador Padre Furusawa", Usuario: "furusawa", Email: "furusawa@solar.local", Senha: "furusawa123", Tipo: 2, NomeUsina: "Usina Solar Padre Furusawa"},
		{Nome: "Operador Teresina", Usuario: "teresina", Email: "teresina@solar.local", Senha: "teresina123", Tipo: 2, NomeUsina: "Usina Teresina"},
		{Nome: "Operador Bela Vista", Usuario: "belavista", Email: "belavista@solar.local", Senha: "belavista123", Tipo: 2, NomeUsina: "Usina Bela Vista"},
		{Nome: "Operador Loyola", Usuario: "loyolausina", Email: "loyolausina@solar.local", Senha: "loyola123", Tipo: 2, NomeUsina: "Usina Loyola"},
		{Nome: "Operador Serra Azul", Usuario: "serraazul", Email: "serraazul@solar.local", Senha: "serraazul123", Tipo: 2, NomeUsina: "Usina Serra Azul"},
		{Nome: "Operador Santa Clara", Usuario: "santaclara", Email: "santaclara@solar.local", Senha: "santaclara123", Tipo: 2, NomeUsina: "Usina Santa Clara"},
	}

	resultado := make(map[string]seedUsuario, len(usuarios))
	for _, item := range usuarios {
		hash, err := bcrypt.GenerateFromPassword([]byte(item.Senha), bcrypt.DefaultCost)
		if err != nil {
			return nil, err
		}
		var usuario seedUsuario
		findErr := db.Where("usuario = ?", item.Usuario).First(&usuario).Error
		if findErr == nil {
			usuario.Nome = item.Nome
			usuario.Email = item.Email
			usuario.Senha = string(hash)
			usuario.Tipo = &item.Tipo
			usuario.Status = &status
			usuario.EmpresaID = &empresaID
			usuario.Colunas = &colunas
			usuario.AlterarSenha = &alterarSenha
			usuario.Modified = &now
			if err := db.Save(&usuario).Error; err != nil {
				return nil, err
			}
		} else {
			usuario = seedUsuario{
				Nome:         item.Nome,
				Usuario:      item.Usuario,
				Tipo:         &item.Tipo,
				EmpresaID:    &empresaID,
				Email:        item.Email,
				Senha:        string(hash),
				Status:       &status,
				Skin:         "dark",
				AlterarSenha: &alterarSenha,
				Colunas:      &colunas,
				Created:      &now,
				Modified:     &now,
			}
			if err := db.Create(&usuario).Error; err != nil {
				return nil, err
			}
		}

		if err := db.Where("usuario_id = ?", usuario.ID).Delete(&models.SolarUsuarioLocalColetaPermissao{}).Error; err != nil {
			return nil, err
		}
		if item.NomeUsina != "" {
			local := locaisPorNome[item.NomeUsina]
			permissao := models.SolarUsuarioLocalColetaPermissao{
				UsuarioID:     &usuario.ID,
				LocalColetaID: &local.ID,
				Created:       &now,
				Modified:      &now,
			}
			if err := db.Create(&permissao).Error; err != nil {
				return nil, err
			}
		}
		resultado[item.Usuario] = usuario
	}

	return resultado, nil
}

func operadorKeyByUsina(nome string) string {
	switch nome {
	case "Usina Solar Padre Furusawa":
		return "furusawa"
	case "Usina Teresina":
		return "teresina"
	case "Usina Bela Vista":
		return "belavista"
	case "Usina Loyola":
		return "loyolausina"
	case "Usina Serra Azul":
		return "serraazul"
	case "Usina Santa Clara":
		return "santaclara"
	default:
		return ""
	}
}

func seedCatalogos(db *gorm.DB, now time.Time) (catalogo, error) {
	cat := catalogo{
		TiposAnexos: map[string]seedTipoAnexo{},
		Unidades:    map[string]seedUnidade{},
		Tipos:       map[string]seedTipoManutencao{},
		Categorias:  map[string]seedCategoriaManutencao{},
		Causas:      map[string]seedCausaManutencao{},
		Acoes:       map[string]seedAcaoManutencao{},
	}

	unidades := []struct {
		Nome  string
		Casas int
	}{
		{"kWh", 2}, {"kW", 2}, {"R$", 2}, {"item", 0}, {"hora", 1}, {"unidade", 0},
	}
	for _, item := range unidades {
		var unidade seedUnidade
		if err := db.Where("nome = ?", item.Nome).First(&unidade).Error; err == nil {
			unidade.CasasDecimais = &item.Casas
			if err := db.Save(&unidade).Error; err != nil {
				return cat, err
			}
			cat.Unidades[item.Nome] = unidade
			continue
		}
		unidade = seedUnidade{Nome: item.Nome, CasasDecimais: &item.Casas}
		if err := db.Create(&unidade).Error; err != nil {
			return cat, err
		}
		cat.Unidades[item.Nome] = unidade
	}

	tiposAnexo := []struct {
		Nome, Descricao string
		Ordem           int
	}{
		{"Foto", "Registro fotografico da manutencao", 1},
		{"Laudo", "Laudo ou relatorio tecnico", 2},
		{"Nota Fiscal", "Comprovante fiscal da intervencao", 3},
		{"Ordem de Servico", "OS da manutencao executada", 4},
	}
	for _, item := range tiposAnexo {
		var row seedTipoAnexo
		if err := db.Where("nome = ?", item.Nome).First(&row).Error; err == nil {
			row.Descricao = item.Descricao
			row.Ordem = &item.Ordem
			row.Modified = &now
			if err := db.Save(&row).Error; err != nil {
				return cat, err
			}
			cat.TiposAnexos[item.Nome] = row
			continue
		}
		row = seedTipoAnexo{Nome: item.Nome, Descricao: item.Descricao, Ordem: &item.Ordem, Created: &now, Modified: &now}
		if err := db.Create(&row).Error; err != nil {
			return cat, err
		}
		cat.TiposAnexos[item.Nome] = row
	}

	tipos := []struct {
		Nome, Descricao string
		Ordem           int
	}{
		{"Corretiva", "Manutencoes por falha ou alarme", 1},
		{"Preventiva", "Rotinas preventivas e inspeções", 2},
		{"Preditiva", "Acoes baseadas em tendencia e diagnostico", 3},
	}
	for _, item := range tipos {
		var row seedTipoManutencao
		kind := 3
		if err := db.Where("nome = ?", item.Nome).First(&row).Error; err == nil {
			row.Descricao = item.Descricao
			row.Ordem = &item.Ordem
			row.Tipo = &kind
			row.Modified = &now
			if err := db.Save(&row).Error; err != nil {
				return cat, err
			}
			cat.Tipos[item.Nome] = row
			continue
		}
		row = seedTipoManutencao{Nome: item.Nome, Descricao: item.Descricao, Tipo: &kind, Ordem: &item.Ordem, Created: &now, Modified: &now}
		if err := db.Create(&row).Error; err != nil {
			return cat, err
		}
		cat.Tipos[item.Nome] = row
	}

	categorias := []struct {
		Nome, Descricao string
		Ordem           int
	}{
		{"Inversor", "Intervencoes em inversores e strings", 1},
		{"Modulo", "Intervencoes em modulos e estrutura", 2},
		{"Infraestrutura", "Cabos, protecoes e quadros", 3},
	}
	for _, item := range categorias {
		var row seedCategoriaManutencao
		kind := 3
		if err := db.Where("nome = ?", item.Nome).First(&row).Error; err == nil {
			row.Descricao = item.Descricao
			row.Ordem = &item.Ordem
			row.Tipo = &kind
			row.Modified = &now
			if err := db.Save(&row).Error; err != nil {
				return cat, err
			}
			cat.Categorias[item.Nome] = row
			continue
		}
		row = seedCategoriaManutencao{Nome: item.Nome, Descricao: item.Descricao, Tipo: &kind, Ordem: &item.Ordem, Created: &now, Modified: &now}
		if err := db.Create(&row).Error; err != nil {
			return cat, err
		}
		cat.Categorias[item.Nome] = row
	}

	causas := []struct {
		Nome, Descricao string
		Ordem           int
	}{
		{"Sujeira", "Acumulo de particulas reduzindo geracao", 1},
		{"Falha de Comunicacao", "Perda de telemetria ou sincronismo", 2},
		{"Sobretensao", "Oscilacao eletrica acima do normal", 3},
		{"Conexao Solta", "Aperto ou conexao com instabilidade", 4},
	}
	for _, item := range causas {
		var row seedCausaManutencao
		kind := 3
		if err := db.Where("nome = ?", item.Nome).First(&row).Error; err == nil {
			row.Descricao = item.Descricao
			row.Ordem = &item.Ordem
			row.Tipo = &kind
			row.Modified = &now
			if err := db.Save(&row).Error; err != nil {
				return cat, err
			}
			cat.Causas[item.Nome] = row
			continue
		}
		row = seedCausaManutencao{Nome: item.Nome, Descricao: item.Descricao, Tipo: &kind, Ordem: &item.Ordem, Created: &now, Modified: &now}
		if err := db.Create(&row).Error; err != nil {
			return cat, err
		}
		cat.Causas[item.Nome] = row
	}

	acoes := []struct {
		Nome, Descricao string
		Ordem           int
	}{
		{"Limpeza Tecnica", "Limpeza com checklist e validacao de geracao", 1},
		{"Troca de Componente", "Substituicao de item com falha", 2},
		{"Reaperto", "Reaperto e reorganizacao de conexoes", 3},
		{"Reset Remoto", "Normalizacao via telecomando", 4},
	}
	for _, item := range acoes {
		var row seedAcaoManutencao
		if err := db.Where("nome = ?", item.Nome).First(&row).Error; err == nil {
			row.Descricao = item.Descricao
			row.Ordem = &item.Ordem
			row.Modified = &now
			if err := db.Save(&row).Error; err != nil {
				return cat, err
			}
			cat.Acoes[item.Nome] = row
			continue
		}
		row = seedAcaoManutencao{Nome: item.Nome, Descricao: item.Descricao, Ordem: &item.Ordem, Created: &now, Modified: &now}
		if err := db.Create(&row).Error; err != nil {
			return cat, err
		}
		cat.Acoes[item.Nome] = row
	}

	ensureTipoCategoria := func(tipo, categoria string) error {
		tipoID := cat.Tipos[tipo].ID
		categoriaID := cat.Categorias[categoria].ID
		var row seedTipoCategoriaManutencao
		if err := db.Where("tipo_manutencao_id = ? AND categoria_manutencao_id = ?", tipoID, categoriaID).First(&row).Error; err == nil {
			return nil
		}
		row = seedTipoCategoriaManutencao{TipoManutencaoID: &tipoID, CategoriaManutencaoID: &categoriaID}
		return db.Create(&row).Error
	}
	ensureCategoriaCausa := func(categoria, causa string) error {
		categoriaID := cat.Categorias[categoria].ID
		causaID := cat.Causas[causa].ID
		var row seedCategoriaCausaManutencao
		if err := db.Where("categoria_manutencao_id = ? AND causa_manutencao_id = ?", categoriaID, causaID).First(&row).Error; err == nil {
			return nil
		}
		row = seedCategoriaCausaManutencao{CategoriaManutencaoID: &categoriaID, CausaManutencaoID: &causaID}
		return db.Create(&row).Error
	}
	ensureCausaAcao := func(causa, acao string) error {
		causaID := cat.Causas[causa].ID
		acaoID := cat.Acoes[acao].ID
		var row seedCausaAcaoManutencao
		if err := db.Where("causa_manutencao_id = ? AND acao_manutencao_id = ?", causaID, acaoID).First(&row).Error; err == nil {
			return nil
		}
		row = seedCausaAcaoManutencao{CausaManutencaoID: &causaID, AcaoManutencaoID: &acaoID}
		return db.Create(&row).Error
	}

	relacoesTC := [][2]string{{"Corretiva", "Inversor"}, {"Corretiva", "Infraestrutura"}, {"Preventiva", "Modulo"}, {"Preventiva", "Infraestrutura"}, {"Preditiva", "Inversor"}}
	for _, pair := range relacoesTC {
		if err := ensureTipoCategoria(pair[0], pair[1]); err != nil {
			return cat, err
		}
	}
	relacoesCC := [][2]string{{"Inversor", "Falha de Comunicacao"}, {"Inversor", "Sobretensao"}, {"Modulo", "Sujeira"}, {"Infraestrutura", "Conexao Solta"}}
	for _, pair := range relacoesCC {
		if err := ensureCategoriaCausa(pair[0], pair[1]); err != nil {
			return cat, err
		}
	}
	relacoesCA := [][2]string{{"Sujeira", "Limpeza Tecnica"}, {"Falha de Comunicacao", "Reset Remoto"}, {"Sobretensao", "Troca de Componente"}, {"Conexao Solta", "Reaperto"}}
	for _, pair := range relacoesCA {
		if err := ensureCausaAcao(pair[0], pair[1]); err != nil {
			return cat, err
		}
	}

	graficos := []seedDadosGrafico{
		{ID: "card", Small: "Card", Tipo: "Indicador", SmallTipo: "indicador", Created: &now, Modified: &now},
		{ID: "bar", Small: "Barra", Tipo: "Grafico de barras", SmallTipo: "barra", Created: &now, Modified: &now},
		{ID: "line", Small: "Linha", Tipo: "Grafico de linhas", SmallTipo: "linha", Created: &now, Modified: &now},
		{ID: "pie", Small: "Pizza", Tipo: "Grafico de pizza", SmallTipo: "pizza", Created: &now, Modified: &now},
	}
	for _, item := range graficos {
		var row seedDadosGrafico
		if err := db.Where("id = ?", item.ID).First(&row).Error; err == nil {
			row.Small = item.Small
			row.Tipo = item.Tipo
			row.SmallTipo = item.SmallTipo
			row.Modified = &now
			if err := db.Save(&row).Error; err != nil {
				return cat, err
			}
			continue
		}
		row = item
		if err := db.Create(&row).Error; err != nil {
			return cat, err
		}
	}

	return cat, nil
}

func garantirLocalColeta(db *gorm.DB, empresaID int, seed usinaSeed, now time.Time) (models.SolarLocalColeta, error) {
	var local models.SolarLocalColeta
	if err := db.Where("nome = ?", seed.Nome).First(&local).Error; err == nil {
		local.Menu = seed.Menu
		local.Descricao = seed.Descricao
		local.Cidade = seed.Cidade
		local.Latitude = seed.Latitude
		local.Longitude = seed.Longitude
		local.EmpresaID = &empresaID
		local.URL = fmt.Sprintf("https://monitor.local/%s", seed.Menu)
		local.Modified = &now
		return local, db.Save(&local).Error
	}

	tipo := 1
	status := 1
	inicio := monthStart(now).AddDate(-5, 0, 0).Unix()
	fim := monthStart(now).AddDate(1, 0, 0).Unix()
	local = models.SolarLocalColeta{
		Menu:      seed.Menu,
		Nome:      seed.Nome,
		Descricao: seed.Descricao,
		Cidade:    seed.Cidade,
		URL:       fmt.Sprintf("https://monitor.local/%s", seed.Menu),
		EmpresaID: &empresaID,
		Tipo:      &tipo,
		Status:    &status,
		Created:   &now,
		Modified:  &now,
		Latitude:  seed.Latitude,
		Longitude: seed.Longitude,
		Inicio:    &inicio,
		Fim:       &fim,
	}
	return local, db.Create(&local).Error
}

func garantirColetores(db *gorm.DB, localID int, seeds []coletorSeed, now time.Time) ([]models.SolarColetor, error) {
	coletores := make([]models.SolarColetor, 0, len(seeds))
	tipo := 1
	status := 1
	multiplicador := 1.0
	acumulador := 1
	periodo := 15
	for index, seed := range seeds {
		var coletor models.SolarColetor
		numeroDiagrama := index + 1
		ordemDiagrama := index + 1
		if err := db.Where("nome = ? AND local_coleta_id = ?", seed.Nome, localID).First(&coletor).Error; err == nil {
			coletor.Menu = slug(seed.Nome)
			coletor.Descricao = seed.Localizacao
			coletor.LocalColetaID = &localID
			coletor.Tipo = &tipo
			coletor.Status = &status
			coletor.NumeroDiagrama = &numeroDiagrama
			coletor.OrdemDiagrama = &ordemDiagrama
			coletor.Multiplicador = &multiplicador
			coletor.Acumulador = &acumulador
			coletor.Periodo = &periodo
			coletor.Modified = &now
			if err := db.Save(&coletor).Error; err != nil {
				return nil, err
			}
			coletores = append(coletores, coletor)
			continue
		}
		coletor = models.SolarColetor{
			Menu:           slug(seed.Nome),
			Nome:           seed.Nome,
			Descricao:      seed.Localizacao,
			Tipo:           &tipo,
			Status:         &status,
			Prefixo:        "",
			Sufixo:         "kWh",
			Acumulador:     &acumulador,
			Periodo:        &periodo,
			LocalColetaID:  &localID,
			Created:        &now,
			Modified:       &now,
			Multiplicador:  &multiplicador,
			NumeroDiagrama: &numeroDiagrama,
			OrdemDiagrama:  &ordemDiagrama,
			Diario:         "sim",
			Mensal:         "sim",
			Anual:          "sim",
			Total:          "sim",
		}
		if err := db.Create(&coletor).Error; err != nil {
			return nil, err
		}
		coletores = append(coletores, coletor)
	}
	return coletores, nil
}

func garantirInversores(db *gorm.DB, localID int, seeds []coletorSeed) error {
	for index, seed := range seeds {
		var inversor models.SolarInversorReal
		numeroDiagrama := index + 1
		if err := db.Where("nome = ? AND local_coleta_id = ?", seed.Nome, localID).First(&inversor).Error; err == nil {
			inversor.Descricao = seed.Localizacao
			inversor.NumeroDiagrama = &numeroDiagrama
			inversor.LocalColetaID = &localID
			if err := db.Save(&inversor).Error; err != nil {
				return err
			}
			continue
		}
		inversor = models.SolarInversorReal{
			LocalColetaID:  &localID,
			NumeroDiagrama: &numeroDiagrama,
			Nome:           seed.Nome,
			Descricao:      seed.Localizacao,
			Arranjos:       "[]",
		}
		if err := db.Create(&inversor).Error; err != nil {
			return err
		}
	}
	return nil
}

func garantirColetoresVirtuais(db *gorm.DB, localID int, seeds []instituicaoSeed, now time.Time) ([]models.SolarColetorVirtual, error) {
	virtuais := make([]models.SolarColetorVirtual, 0, len(seeds))
	tipo := 1
	status := 1
	multiplicador := 1.0
	for _, seed := range seeds {
		nome := "Resumo " + seed.Nome
		var virtual models.SolarColetorVirtual
		if err := db.Where("nome = ? AND local_coleta_id = ?", nome, localID).First(&virtual).Error; err == nil {
			virtual.Cliente = seed.Nome
			virtual.NumeroCliente = seed.NumeroCliente
			virtual.Menu = slug(nome)
			virtual.Descricao = "Resumo consolidado mensal da instituicao"
			virtual.LocalColetaID = &localID
			virtual.LocalGeracaoID = &localID
			virtual.Multiplicador = &multiplicador
			virtual.Modified = &now
			if err := db.Save(&virtual).Error; err != nil {
				return nil, err
			}
			virtuais = append(virtuais, virtual)
			continue
		}
		virtual = models.SolarColetorVirtual{
			Menu:           slug(nome),
			Nome:           nome,
			Descricao:      "Resumo consolidado mensal da instituicao",
			Tipo:           &tipo,
			Status:         &status,
			Prefixo:        "",
			Sufixo:         "kWh",
			LocalColetaID:  &localID,
			LocalGeracaoID: &localID,
			Created:        &now,
			Modified:       &now,
			Multiplicador:  &multiplicador,
			Cliente:        seed.Nome,
			NumeroCliente:  seed.NumeroCliente,
			Diario:         "sim",
			Mensal:         "sim",
			Anual:          "sim",
			Total:          "sim",
		}
		if err := db.Create(&virtual).Error; err != nil {
			return nil, err
		}
		virtuais = append(virtuais, virtual)
	}
	return virtuais, nil
}

func garantirDataPoints(db *gorm.DB, coletores []models.SolarColetor, virtuais []models.SolarColetorVirtual, now time.Time) error {
	nextID := 1000
	for _, coletor := range coletores {
		id := fmt.Sprintf("seed-%s", slug(coletor.Nome))
		pointID := nextID + coletor.ID
		var row seedDataPoint
		if err := db.Where("id = ?", id).First(&row).Error; err == nil {
			row.DataPointID = &pointID
			row.DataPointNome = coletor.Nome
			row.DataSourceNome = "seed-mysql-post"
			row.Modified = &now
			if err := db.Save(&row).Error; err != nil {
				return err
			}
		} else {
			row = seedDataPoint{ID: id, DataPointID: &pointID, DataPointNome: coletor.Nome, DataSourceNome: "seed-mysql-post", Created: &now, Modified: &now}
			if err := db.Create(&row).Error; err != nil {
				return err
			}
		}
	}
	for _, virtual := range virtuais {
		id := fmt.Sprintf("seed-%s", slug(virtual.Nome))
		pointID := nextID + 5000 + virtual.ID
		var row seedDataPoint
		if err := db.Where("id = ?", id).First(&row).Error; err == nil {
			row.DataPointID = &pointID
			row.DataPointNome = virtual.Nome
			row.DataSourceNome = "seed-virtual"
			row.Modified = &now
			if err := db.Save(&row).Error; err != nil {
				return err
			}
		} else {
			row = seedDataPoint{ID: id, DataPointID: &pointID, DataPointNome: virtual.Nome, DataSourceNome: "seed-virtual", Created: &now, Modified: &now}
			if err := db.Create(&row).Error; err != nil {
				return err
			}
		}
	}
	return nil
}

func garantirRelacoesColetores(db *gorm.DB, coletores []models.SolarColetor, virtuais []models.SolarColetorVirtual) error {
	if len(coletores) == 0 {
		return nil
	}
	ids := make([]int, 0, len(coletores))
	for _, coletor := range coletores {
		ids = append(ids, coletor.ID)
	}
	if err := db.Where("coletor_master_id IN ? OR coletor_id IN ?", ids, ids).Delete(&seedColetorRelacao{}).Error; err != nil {
		return err
	}
	rows := make([]seedColetorRelacao, 0, len(coletores)-1)
	for index := 1; index < len(coletores); index++ {
		ordem := index
		maximo := round(4200 + float64(index)*180)
		rows = append(rows, seedColetorRelacao{
			ColetorMasterID: &coletores[0].ID,
			ColetorID:       &coletores[index].ID,
			Cor:             []string{"#0ea55b", "#34d399", "#16a34a", "#0f766e"}[index%4],
			Nome:            fmt.Sprintf("Arranjo %02d", index+1),
			Ordem:           &ordem,
			Maximo:          &maximo,
		})
	}
	if len(rows) > 0 {
		if err := db.Create(&rows).Error; err != nil {
			return err
		}
	}

	virtualIDs := make([]int, 0, len(virtuais))
	for _, virtual := range virtuais {
		virtualIDs = append(virtualIDs, virtual.ID)
	}
	if len(virtualIDs) > 0 {
		if err := db.Where("coletor_id IN ? OR coletor_virtual_id IN ?", ids, virtualIDs).Delete(&seedColetorRelacaoVirtual{}).Error; err != nil {
			return err
		}
		if err := db.Where("coletor_virtual_rel_id IN ? OR coletor_virtual_id IN ?", virtualIDs, virtualIDs).Delete(&seedColetorVirtualRelacao{}).Error; err != nil {
			return err
		}
	}

	relVirtuais := make([]seedColetorRelacaoVirtual, 0, len(virtuais)*3)
	for vIndex, virtual := range virtuais {
		limit := min(3, len(coletores))
		for cIndex := 0; cIndex < limit; cIndex++ {
			ordem := cIndex + 1
			relVirtuais = append(relVirtuais, seedColetorRelacaoVirtual{
				ColetorID:        &coletores[(vIndex+cIndex)%len(coletores)].ID,
				ColetorVirtualID: &virtual.ID,
				Cor:              []string{"#059669", "#10b981", "#4ade80"}[cIndex%3],
				Ordem:            &ordem,
			})
		}
	}
	if len(relVirtuais) > 0 {
		if err := db.Create(&relVirtuais).Error; err != nil {
			return err
		}
	}

	virtualPairs := make([]seedColetorVirtualRelacao, 0, len(virtuais)-1)
	for index := 1; index < len(virtuais); index++ {
		ordem := index
		virtualPairs = append(virtualPairs, seedColetorVirtualRelacao{
			ColetorVirtualRelID: &virtuais[0].ID,
			ColetorVirtualID:    &virtuais[index].ID,
			Cor:                 "#22c55e",
			Ordem:               &ordem,
		})
	}
	if len(virtualPairs) > 0 {
		if err := db.Create(&virtualPairs).Error; err != nil {
			return err
		}
	}
	return nil
}

func garantirMedidores(db *gorm.DB, localID int, usina usinaSeed, coletores []models.SolarColetor, now time.Time) ([]seedMedidor, error) {
	tipo := 1
	status := 1
	constKW := 1.0
	constKWH := 1.0
	demandaBase := round(usina.BaseGeracao / 6.2)
	medidores := make([]seedMedidor, 0, 2)
	for index := 0; index < 2; index++ {
		nome := fmt.Sprintf("%s MED-%02d", strings.ToUpper(usina.Menu[len(usina.Menu)-3:]), index+1)
		var medidor seedMedidor
		if err := db.Where("nome = ? AND local_coleta_id = ?", nome, localID).First(&medidor).Error; err == nil {
			medidor.DemandaContratada = float64Ptr(demandaBase + float64(index*250))
			medidor.Tipo = &tipo
			medidor.Status = &status
			medidor.ConstanteKW = &constKW
			medidor.ConstanteKWH = &constKWH
			medidor.Modified = &now
			assignMedidorColetores(&medidor, coletores, index)
			if err := db.Save(&medidor).Error; err != nil {
				return nil, err
			}
			medidores = append(medidores, medidor)
			continue
		}
		medidor = seedMedidor{
			Nome:              nome,
			DemandaContratada: float64Ptr(demandaBase + float64(index*250)),
			UltimaData:        int64Ptr(now.UnixMilli()),
			ConstanteKW:       &constKW,
			ConstanteKWH:      &constKWH,
			Tipo:              &tipo,
			Status:            &status,
			LocalColetaID:     &localID,
			Created:           &now,
			Modified:          &now,
		}
		assignMedidorColetores(&medidor, coletores, index)
		if err := db.Create(&medidor).Error; err != nil {
			return nil, err
		}
		medidores = append(medidores, medidor)
	}
	return medidores, nil
}

func assignMedidorColetores(medidor *seedMedidor, coletores []models.SolarColetor, offset int) {
	if len(coletores) == 0 {
		return
	}
	medidor.PACPID = &coletores[(offset+0)%len(coletores)].ID
	medidor.PACID = &coletores[(offset+1)%len(coletores)].ID
	medidor.PAIPID = &coletores[(offset+2)%len(coletores)].ID
	medidor.PAIID = &coletores[(offset+3)%len(coletores)].ID
	medidor.DAPID = &coletores[(offset+4)%len(coletores)].ID
	medidor.DAID = &coletores[(offset+5)%len(coletores)].ID
	medidor.EAPID = &coletores[(offset+6)%len(coletores)].ID
	medidor.EAID = &coletores[(offset+7)%len(coletores)].ID
}

func garantirPaginasGruposGraficos(db *gorm.DB, local models.SolarLocalColeta, usina usinaSeed, coletores []models.SolarColetor, virtuais []models.SolarColetorVirtual, medidores []seedMedidor, now time.Time) ([]seedPagina, error) {
	tipo := 1
	atualizar := 15
	paginas := make([]seedPagina, 0, 2+len(virtuais))
	basePages := []seedPagina{
		{
			Tipo:          &tipo,
			Titulo:        usina.Nome,
			Small:         "dashboard",
			Nome:          "Dashboard " + usina.Nome,
			Menu:          slug("dashboard-" + usina.Nome),
			URL:           "/dashboard/" + slug(usina.Nome),
			Atualizar:     &atualizar,
			Descricao:     "Painel consolidado da usina",
			LocalColetaID: &local.ID,
			Cabecalho:     "Resumo operacional",
			Cor:           "#0ea55b",
			Cor1:          "#111827",
			Cor2:          "#22c55e",
			Cor3:          "#86efac",
			Email:         "relatorios@solar.local",
			Assunto:       "Resumo operacional " + usina.Nome,
			Conteudo:      "Relatorio automatico consolidado",
			Created:       &now,
			Modified:      &now,
		},
		{
			Tipo:          &tipo,
			Titulo:        "Relatorio " + usina.Nome,
			Small:         "relatorio",
			Nome:          "Relatorio " + usina.Nome,
			Menu:          slug("relatorio-" + usina.Nome),
			URL:           "/relatorio/" + slug(usina.Nome),
			Atualizar:     &atualizar,
			Descricao:     "Relatorio tecnico e financeiro",
			LocalColetaID: &local.ID,
			Cabecalho:     "Relatorio mensal",
			Cor:           "#16a34a",
			Cor1:          "#0f172a",
			Cor2:          "#4ade80",
			Created:       &now,
			Modified:      &now,
		},
	}

	for _, pageSeed := range basePages {
		var page seedPagina
		if err := db.Where("menu = ? AND local_coleta_id = ?", pageSeed.Menu, local.ID).First(&page).Error; err == nil {
			page.Titulo = pageSeed.Titulo
			page.Nome = pageSeed.Nome
			page.URL = pageSeed.URL
			page.Descricao = pageSeed.Descricao
			page.Cabecalho = pageSeed.Cabecalho
			page.Modified = &now
			if err := db.Save(&page).Error; err != nil {
				return nil, err
			}
			paginas = append(paginas, page)
		} else {
			page = pageSeed
			if err := db.Create(&page).Error; err != nil {
				return nil, err
			}
			paginas = append(paginas, page)
		}
	}

	for _, virtual := range virtuais {
		var page seedPagina
		menu := slug("cliente-" + virtual.Cliente)
		if err := db.Where("menu = ? AND local_coleta_id = ?", menu, local.ID).First(&page).Error; err == nil {
			page.Titulo = virtual.Cliente
			page.Nome = "Cliente " + virtual.Cliente
			page.ColetorVirtualID = &virtual.ID
			page.Cliente = virtual.Cliente
			page.NumeroCliente = virtual.NumeroCliente
			page.Modified = &now
			if err := db.Save(&page).Error; err != nil {
				return nil, err
			}
			paginas = append(paginas, page)
		} else {
			page = seedPagina{
				Tipo:             &tipo,
				Titulo:           virtual.Cliente,
				Small:            "cliente",
				Nome:             "Cliente " + virtual.Cliente,
				Menu:             menu,
				URL:              "/cliente/" + menu,
				Atualizar:        &atualizar,
				Descricao:        "Pagina demonstrativa da instituicao",
				LocalColetaID:    &local.ID,
				ColetorVirtualID: &virtual.ID,
				Cliente:          virtual.Cliente,
				NumeroCliente:    virtual.NumeroCliente,
				Cabecalho:        "Indicadores da instituicao",
				Cor:              "#22c55e",
				Created:          &now,
				Modified:         &now,
			}
			if err := db.Create(&page).Error; err != nil {
				return nil, err
			}
			paginas = append(paginas, page)
		}
	}

	for _, page := range paginas {
		if err := db.Where("pagina_id = ?", page.ID).Delete(&seedGrafico{}).Error; err != nil {
			return nil, err
		}
		if err := db.Where("pagina_id = ?", page.ID).Delete(&seedGrupo{}).Error; err != nil {
			return nil, err
		}
		grupos := []seedGrupo{
			{Menu: slug(page.Menu + "-resumo"), Titulo: "Resumo", Small: "cards", Ordem: intPtr(1), Coluna1: intPtr(6), Coluna2: intPtr(6), Coluna3: intPtr(0), Coluna4: intPtr(0), PaginaID: &page.ID, Created: &now, Modified: &now, Imprime: intPtr(1)},
			{Menu: slug(page.Menu + "-graficos"), Titulo: "Graficos", Small: "charts", Ordem: intPtr(2), Coluna1: intPtr(12), Coluna2: intPtr(0), Coluna3: intPtr(0), Coluna4: intPtr(0), PaginaID: &page.ID, Created: &now, Modified: &now, Imprime: intPtr(1)},
		}
		if err := db.Create(&grupos).Error; err != nil {
			return nil, err
		}
		graficos := make([]seedGrafico, 0, 5)
		graficos = append(graficos, seedGrafico{Ordem: intPtr(1), Coluna: intPtr(6), Tipo: intPtr(1), PaginaID: &page.ID, GrupoID: &grupos[0].ID, LocalColetaID: &local.ID, Nome: "Geracao total", Legenda: "kWh", Imprime: intPtr(1), Created: &now, Modified: &now})
		if len(coletores) > 0 {
			graficos = append(graficos, seedGrafico{Ordem: intPtr(2), Coluna: intPtr(6), Tipo: intPtr(2), PaginaID: &page.ID, GrupoID: &grupos[1].ID, ColetorID: &coletores[0].ID, LocalColetaID: &local.ID, Nome: "Geracao diaria", Legenda: "kWh", Imprime: intPtr(1), Created: &now, Modified: &now})
		}
		if page.ColetorVirtualID != nil {
			graficos = append(graficos, seedGrafico{Ordem: intPtr(3), Coluna: intPtr(6), Tipo: intPtr(3), PaginaID: &page.ID, GrupoID: &grupos[1].ID, ColetorVirtualID: page.ColetorVirtualID, LocalColetaID: &local.ID, Nome: "Economia", Legenda: "R$", Imprime: intPtr(1), Created: &now, Modified: &now})
		}
		if len(medidores) > 0 {
			graficos = append(graficos, seedGrafico{Ordem: intPtr(4), Coluna: intPtr(6), Tipo: intPtr(2), PaginaID: &page.ID, GrupoID: &grupos[1].ID, MedidorID: &medidores[0].ID, LocalColetaID: &local.ID, Nome: "Consumo medido", Legenda: "kWh", Imprime: intPtr(1), Created: &now, Modified: &now})
		}
		if err := db.Create(&graficos).Error; err != nil {
			return nil, err
		}
	}

	return paginas, nil
}

func gerarColetas(db *gorm.DB, localID int, usina usinaSeed, coletores []models.SolarColetor, months int) error {
	ids := make([]int, 0, len(coletores))
	for _, coletor := range coletores {
		ids = append(ids, coletor.ID)
	}
	if len(ids) == 0 {
		return nil
	}
	if err := db.Where("coletor_id IN ?", ids).Delete(&seedColeta{}).Error; err != nil {
		return err
	}

	end := monthStart(time.Now())
	tipo := 1
	rows := make([]seedColeta, 0, months*32*len(coletores))
	for offset := months - 1; offset >= 0; offset-- {
		month := end.AddDate(0, -offset, 0)
		days := daysInMonth(month)
		seasonal := 0.82 + ((math.Sin(float64(month.Month())/12*math.Pi*2-0.7)+1)/2)*0.36
		variation := 0.94 + float64((offset*11+localID*3)%14)/100
		monthlyGeneration := round(usina.BaseGeracao * seasonal * variation)
		for day := 1; day <= days; day++ {
			date := time.Date(month.Year(), month.Month(), day, 12, 0, 0, 0, time.Local)
			dataUnix := date.UnixMilli()
			dayFactor := 0.72 + ((math.Sin(float64(day)/float64(days)*math.Pi)+1)/2)*0.56
			totalDayGeneration := monthlyGeneration / float64(days) * dayFactor
			for index, coletor := range coletores {
				geracao := round(totalDayGeneration * usina.Coletores[index].Peso)
				rows = append(rows, seedColeta{
					ColetorID: &coletor.ID,
					Data:      &dataUnix,
					Maximo:    &geracao,
					Tipo:      &tipo,
				})
			}
		}
	}
	return db.CreateInBatches(rows, 1000).Error
}

func gerarColetasVirtuais(db *gorm.DB, localID int, usina usinaSeed, virtuais []models.SolarColetorVirtual, seeds []instituicaoSeed, months int) error {
	ids := make([]int, 0, len(virtuais))
	for _, virtual := range virtuais {
		ids = append(ids, virtual.ID)
	}
	if len(ids) == 0 {
		return nil
	}
	if err := db.Where("coletor_virtual_id IN ?", ids).Delete(&models.SolarColetaVirtual{}).Error; err != nil {
		return err
	}

	end := monthStart(time.Now())
	rows := make([]models.SolarColetaVirtual, 0, months*len(virtuais))
	for virtualIndex, virtual := range virtuais {
		seed := seeds[virtualIndex]
		accSaldoHFP := 0.0
		accSaldoHP := 0.0
		ultimoValor := 0.0
		ultimaData := int64(0)
		for offset := months - 1; offset >= 0; offset-- {
			month := end.AddDate(0, -offset, 0)
			dataUnix := month.UnixMilli()
			seasonal := 0.82 + ((math.Sin(float64(month.Month())/12*math.Pi*2-0.7)+1)/2)*0.36
			variation := 0.93 + float64((offset*7+virtual.ID)%10)/100
			generated := round(usina.BaseGeracao * seasonal * variation * (1 + seed.FatorGeracao))
			projected := round(generated * (1.12 + float64((offset+virtualIndex)%4)*0.03))
			consumptionFactor := 0.88 + float64((offset+virtualIndex)%6)*0.05
			consumoTotal := round(seed.ConsumoBase * consumptionFactor)
			consumoHFP := round(consumoTotal * 0.91)
			consumoHP := round(consumoTotal - consumoHFP)
			injectedTotal := round(generated * (seed.PercentualCliente / 100))
			if seed.PercentualCliente == 0 {
				injectedTotal = round(math.Min(consumoTotal*0.92, generated*0.16))
			}
			if seed.SaldoSempreZero && injectedTotal > consumoTotal {
				injectedTotal = consumoTotal
			}
			injetadoHFP := round(injectedTotal * 0.72)
			injetadoHP := round(injectedTotal - injetadoHFP)
			economia := round(seed.FaturaBase * (0.16 + float64((offset+virtualIndex)%5)*0.035))
			if seed.PercentualCliente > 0 {
				economia = round(seed.FaturaBase * (seed.PercentualCliente / 100) * 0.42)
			}
			economiaHFP := round(economia * 0.78)
			economiaHP := round(economia - economiaHFP)
			saldoHFP := round(math.Max(injetadoHFP-consumoHFP, 0))
			saldoHP := round(math.Max(injetadoHP-consumoHP, 0))
			if seed.SaldoSempreZero {
				saldoHFP = 0
				saldoHP = 0
			}
			deficitDemanda := 0.0
			if !seed.SaldoSempreZero {
				deficitDemanda = round(float64((offset+virtualIndex)%6) * 110 * (0.8 + seed.FatorGeracao))
			}
			demandaBase := round(seed.FaturaBase * (0.09 + float64((offset+2)%4)*0.01))
			percInjetado := round((injetadoHFP + injetadoHP) / math.Max(generated, 1) * 100)
			demandaUnicoKW := round(demandaBase / 12)
			demandaSemICMSKW := round(demandaBase / 14)
			demandaSemICMSValor := round(demandaBase * 0.72)
			demanda := round(demandaBase * 0.28)
			disponibilidadeKW := round(generated * 0.015)
			disponibilidadeValor := round(disponibilidadeKW * 0.85)
			rows = append(rows, models.SolarColetaVirtual{
				ColetorVirtualID:     &virtual.ID,
				Data:                 &dataUnix,
				Valor:                &generated,
				ValorRef:             &projected,
				EconomiaHFP:          &economiaHFP,
				EconomiaHP:           &economiaHP,
				PercInjetado:         &percInjetado,
				ConsumoHFP:           &consumoHFP,
				ConsumoHP:            &consumoHP,
				InjetadoHFP:          &injetadoHFP,
				InjetadoHP:           &injetadoHP,
				SaldoHFP:             &saldoHFP,
				SaldoHP:              &saldoHP,
				DeficitDemanda:       &deficitDemanda,
				DemandaUnicoKW:       &demandaUnicoKW,
				DemandaUnicoValor:    &demandaBase,
				DemandaSemICMSKW:     &demandaSemICMSKW,
				DemandaSemICMSValor:  &demandaSemICMSValor,
				Demanda:              &demanda,
				DemandaAnterior:      &demandaBase,
				DisponibilidadeKW:    &disponibilidadeKW,
				DisponibilidadeValor: &disponibilidadeValor,
				Created:              ptrTime(month),
				Modified:             ptrTime(month),
				LogEmail:             "",
			})
			accSaldoHFP += saldoHFP
			accSaldoHP += saldoHP
			ultimoValor = generated
			ultimaData = dataUnix
		}
		saldoAcumulado := round(accSaldoHFP + accSaldoHP)
		if seed.SaldoSempreZero {
			saldoAcumulado = 0
		}
		virtual.UltmaData = &ultimaData
		virtual.Referencia = &ultimoValor
		virtual.ValorInicial = &ultimoValor
		virtual.UltimoValor = &saldoAcumulado
		virtual.LocalColetaID = &localID
		virtual.LocalGeracaoID = &localID
		if err := db.Save(&virtual).Error; err != nil {
			return err
		}
	}
	return db.CreateInBatches(rows, 500).Error
}

func gerarClimas(db *gorm.DB, localID int, months int, now time.Time) error {
	if err := db.Where("local_coleta_id = ?", localID).Delete(&models.SolarClima{}).Error; err != nil {
		return err
	}
	climas := []string{"Ensolarado", "Parcialmente Nublado", "Nublado", "Chuvoso"}
	rows := make([]models.SolarClima, 0, months*31)
	end := monthStart(now)
	for offset := months - 1; offset >= 0; offset-- {
		month := end.AddDate(0, -offset, 0)
		for day := 1; day <= daysInMonth(month); day++ {
			date := time.Date(month.Year(), month.Month(), day, 9, 0, 0, 0, time.Local)
			dataUnix := date.UnixMilli()
			climaAtual := climas[(offset+day+localID)%len(climas)]
			rows = append(rows, models.SolarClima{
				Data:          &dataUnix,
				Clima:         climaAtual,
				Icon:          "01d",
				JSON:          fmt.Sprintf("{\"clima\":\"%s\",\"origem\":\"seed\"}", climaAtual),
				LocalColetaID: &localID,
				DataRef:       &dataUnix,
				Created:       ptrTime(date),
				Modified:      ptrTime(date),
			})
		}
	}
	return db.CreateInBatches(rows, 1000).Error
}

func gerarLeituras(db *gorm.DB, medidores []seedMedidor, months int, now time.Time) error {
	ids := make([]int, 0, len(medidores))
	for _, medidor := range medidores {
		ids = append(ids, medidor.ID)
	}
	if len(ids) == 0 {
		return nil
	}
	if err := db.Where("medidor_id IN ?", ids).Delete(&seedLeitura{}).Error; err != nil {
		return err
	}
	rows := make([]seedLeitura, 0, len(ids)*months)
	end := monthStart(now)
	for _, medidor := range medidores {
		energiaBase := 120000 + medidor.ID*900
		for offset := months - 1; offset >= 0; offset-- {
			month := end.AddDate(0, -offset, 0)
			dataUnix := month.UnixMilli()
			energia := energiaBase + (months-offset)*1700
			reativa := int(float64(energia) * 0.18)
			bits := 255 - (offset % 5)
			dia := month.Day()
			mes := int(month.Month())
			ano := month.Year()
			hora := 12
			minuto := 0
			rows = append(rows, seedLeitura{
				MedidorID:      &medidor.ID,
				Data:           &dataUnix,
				Bits:           &bits,
				EnergiaAtiva:   &energia,
				EnergiaReativa: &reativa,
				Dia:            &dia,
				Mes:            &mes,
				Ano:            &ano,
				Hora:           &hora,
				Minuto:         &minuto,
				Created:        ptrTime(month),
				Modified:       ptrTime(month),
			})
		}
	}
	return db.CreateInBatches(rows, 500).Error
}

func gerarReferencias(db *gorm.DB, coletores []models.SolarColetor, virtuais []models.SolarColetorVirtual, usina usinaSeed, months int, now time.Time) error {
	coletorIDs := make([]int, 0, len(coletores))
	virtualIDs := make([]int, 0, len(virtuais))
	for _, coletor := range coletores {
		coletorIDs = append(coletorIDs, coletor.ID)
	}
	for _, virtual := range virtuais {
		virtualIDs = append(virtualIDs, virtual.ID)
	}
	if len(coletorIDs) > 0 {
		if err := db.Where("coletor_id IN ?", coletorIDs).Delete(&seedReferencia{}).Error; err != nil {
			return err
		}
	}
	if len(virtualIDs) > 0 {
		if err := db.Where("coletor_virtual_id IN ?", virtualIDs).Delete(&seedReferencia{}).Error; err != nil {
			return err
		}
	}

	tipo := 1
	rows := make([]seedReferencia, 0, (len(coletores)+len(virtuais))*months)
	end := monthStart(now)
	for offset := months - 1; offset >= 0; offset-- {
		month := end.AddDate(0, -offset, 0)
		dataUnix := month.UnixMilli()
		fim := month.AddDate(0, 1, 0).Add(-time.Millisecond).UnixMilli()
		for index, coletor := range coletores {
			value := round((usina.BaseGeracao / float64(len(coletores))) * (1.04 + float64((offset+index)%4)*0.03))
			rows = append(rows, seedReferencia{
				ColetorID: &coletor.ID,
				Data:      &dataUnix,
				Valor:     &value,
				Tipo:      &tipo,
				Inicio:    &dataUnix,
				Fim:       &fim,
				Created:   ptrTime(month),
				Modified:  ptrTime(month),
			})
		}
		for index, virtual := range virtuais {
			value := round(usina.BaseGeracao * (0.12 + float64((index+1))*0.04))
			rows = append(rows, seedReferencia{
				ColetorVirtualID: &virtual.ID,
				Data:             &dataUnix,
				Valor:            &value,
				Tipo:             &tipo,
				Inicio:           &dataUnix,
				Fim:              &fim,
				Created:          ptrTime(month),
				Modified:         ptrTime(month),
			})
		}
	}
	return db.CreateInBatches(rows, 500).Error
}

func garantirEventos(db *gorm.DB, local models.SolarLocalColeta, coletores []models.SolarColetor, virtuais []models.SolarColetorVirtual, now time.Time) ([]seedEvento, error) {
	status := 1
	eventType := 1
	offset := 15
	contOffset := 2
	prioCom := 2
	prioParam := 2
	seeds := []seedEvento{
		{
			Nome:                  "Queda de Geracao " + local.Nome,
			Menu:                  slug("evento-geracao-" + local.Nome),
			Status:                &status,
			Tipo:                  &eventType,
			Offset:                &offset,
			ContOffset:            &contOffset,
			Minimo:                float64Ptr(900),
			Maximo:                float64Ptr(999999),
			Email:                 "alertas@solar.local",
			Inicio:                "07:00",
			Fim:                   "19:00",
			PrioridadeComunicacao: &prioCom,
			PrioridadeParametro:   &prioParam,
			LocalColetaID:         &local.ID,
			NumeroDiagrama:        intPtr(1),
			Created:               &now,
			Modified:              &now,
		},
		{
			Nome:                  "Sobretensao " + local.Nome,
			Menu:                  slug("evento-tensao-" + local.Nome),
			Status:                &status,
			Tipo:                  &eventType,
			Offset:                &offset,
			ContOffset:            &contOffset,
			Minimo:                float64Ptr(0),
			Maximo:                float64Ptr(5100),
			Email:                 "alertas@solar.local",
			Inicio:                "00:00",
			Fim:                   "23:59",
			PrioridadeComunicacao: &prioCom,
			PrioridadeParametro:   &prioParam,
			LocalColetaID:         &local.ID,
			NumeroDiagrama:        intPtr(2),
			Created:               &now,
			Modified:              &now,
		},
	}
	if len(coletores) > 0 {
		seeds[0].ColetorID = &coletores[0].ID
		seeds[1].ColetorID = &coletores[min(1, len(coletores)-1)].ID
	}
	if len(virtuais) > 0 {
		virtualEvent := seedEvento{
			Nome:                  "Consumo Elevado " + local.Nome,
			Menu:                  slug("evento-consumo-" + local.Nome),
			Status:                &status,
			Tipo:                  &eventType,
			Offset:                &offset,
			ContOffset:            &contOffset,
			Minimo:                float64Ptr(0),
			Maximo:                float64Ptr(999999),
			Email:                 "alertas@solar.local",
			Inicio:                "08:00",
			Fim:                   "18:00",
			PrioridadeComunicacao: &prioCom,
			PrioridadeParametro:   &prioParam,
			LocalColetaID:         &local.ID,
			ColetorVirtualID:      &virtuais[0].ID,
			NumeroDiagrama:        intPtr(3),
			Created:               &now,
			Modified:              &now,
		}
		seeds = append(seeds, virtualEvent)
	}

	result := make([]seedEvento, 0, len(seeds))
	for _, seed := range seeds {
		var evento seedEvento
		if err := db.Where("menu = ? AND local_coleta_id = ?", seed.Menu, local.ID).First(&evento).Error; err == nil {
			evento = seed
			evento.ID = seed.ID
		}
		if evento.ID != 0 {
			var current seedEvento
			if err := db.Where("menu = ? AND local_coleta_id = ?", seed.Menu, local.ID).First(&current).Error; err == nil {
				current.Nome = seed.Nome
				current.ColetorID = seed.ColetorID
				current.ColetorVirtualID = seed.ColetorVirtualID
				current.Minimo = seed.Minimo
				current.Maximo = seed.Maximo
				current.Modified = &now
				if err := db.Save(&current).Error; err != nil {
					return nil, err
				}
				result = append(result, current)
				continue
			}
		}
		if err := db.Create(&seed).Error; err != nil {
			return nil, err
		}
		result = append(result, seed)
	}
	if len(result) > 1 {
		if err := db.Where("evento_pai_id = ? OR evento_filho_id = ?", result[0].ID, result[1].ID).Delete(&seedEventoRelacao{}).Error; err == nil {
			for index := 1; index < len(result); index++ {
				rel := seedEventoRelacao{EventoPaiID: &result[0].ID, EventoFilhoID: &result[index].ID}
				if err := db.Create(&rel).Error; err != nil {
					return nil, err
				}
			}
		}
	}
	return result, nil
}

func gerarAlarmes(db *gorm.DB, eventos []seedEvento, cat catalogo, admin seedUsuario, now time.Time) error {
	ids := make([]int, 0, len(eventos))
	for _, evento := range eventos {
		ids = append(ids, evento.ID)
	}
	if len(ids) == 0 {
		return nil
	}
	if err := db.Where("evento_id IN ?", ids).Delete(&seedAlarme{}).Error; err != nil {
		return err
	}
	rows := make([]seedAlarme, 0, len(eventos)*8)
	status := 1
	manual := 0
	horas := int64(0)
	for index, evento := range eventos {
		categoriaID := cat.Categorias["Inversor"].ID
		tipoID := cat.Tipos["Corretiva"].ID
		causaID := cat.Causas["Falha de Comunicacao"].ID
		for offset := 0; offset < 8; offset++ {
			start := now.AddDate(0, -(offset + 1), -((index + offset) % 9))
			end := start.Add(time.Duration(2+offset%5) * time.Hour)
			valor := round(*evento.Minimo + 180 + float64(offset*90))
			if evento.Maximo != nil && *evento.Maximo < valor {
				valor = round(*evento.Maximo + float64(25+offset*5))
			}
			rows = append(rows, seedAlarme{
				EventoID:              &evento.ID,
				Status:                &status,
				Valor:                 &valor,
				Minimo:                evento.Minimo,
				Maximo:                evento.Maximo,
				Inicio:                int64Ptr(start.UnixMilli()),
				Fim:                   int64Ptr(end.UnixMilli()),
				Reconhecido:           int64Ptr(end.UnixMilli()),
				Referencia:            float64Ptr(valor * 0.95),
				Usuario:               admin.Usuario,
				Descricao:             "Ocorrencia automatica gerada pela seed",
				CategoriaManutencaoID: &categoriaID,
				TipoManutencaoID:      &tipoID,
				CausaManutencaoID:     &causaID,
				Lembrete:              int64Ptr(end.Add(24 * time.Hour).UnixMilli()),
				HorasContabilizadas:   &horas,
				Manual:                &manual,
			})
		}
	}
	return db.CreateInBatches(rows, 200).Error
}

func garantirManutencoes(db *gorm.DB, local models.SolarLocalColeta, admin seedUsuario, cat catalogo, now time.Time) error {
	seeds := []struct {
		Nome, Responsavel, Descricao, Observacao string
		Tipo, Categoria, Causa, Acao             string
		Status                                   int
		InicioOffset, FimOffset                  int
	}{
		{"Inspecao mensal " + local.Nome, "Equipe CEDEN", "Checklist de geracao e telemetria", "Sem intercorrencias graves", "Preventiva", "Modulo", "Sujeira", "Limpeza Tecnica", 2, -30, -29},
		{"Reaperto quadro " + local.Nome, "Equipe Campo", "Reaperto de conexoes no quadro principal", "Oscilacao estabilizada", "Corretiva", "Infraestrutura", "Conexao Solta", "Reaperto", 3, -55, -54},
		{"Reset telecomando " + local.Nome, "NOC CEDEN", "Normalizacao de comunicacao remota", "Telemetria retomada", "Corretiva", "Inversor", "Falha de Comunicacao", "Reset Remoto", 3, -10, -10},
	}

	for index, item := range seeds {
		inicio := now.AddDate(0, 0, item.InicioOffset)
		fim := now.AddDate(0, 0, item.FimOffset)
		tipoID := cat.Tipos[item.Tipo].ID
		categoriaID := cat.Categorias[item.Categoria].ID
		causaID := cat.Causas[item.Causa].ID
		acaoID := cat.Acoes[item.Acao].ID
		var manutencao seedManutencao
		if err := db.Where("nome = ? AND local_coleta_id = ?", item.Nome, local.ID).First(&manutencao).Error; err == nil {
			manutencao.Responsavel = item.Responsavel
			manutencao.Descricao = item.Descricao
			manutencao.Observacao = item.Observacao
			manutencao.TipoManutencaoID = &tipoID
			manutencao.CategoriaManutencaoID = &categoriaID
			manutencao.CausaManutencaoID = &causaID
			manutencao.AcaoManutencaoID = &acaoID
			manutencao.UsuarioID = &admin.ID
			manutencao.Status = &item.Status
			manutencao.Inicio = &inicio
			manutencao.Fim = &fim
			manutencao.Modified = &now
			if err := db.Save(&manutencao).Error; err != nil {
				return err
			}
		} else {
			manutencao = seedManutencao{
				Nome:                  item.Nome,
				Responsavel:           item.Responsavel,
				Descricao:             item.Descricao,
				Observacao:            item.Observacao,
				TipoManutencaoID:      &tipoID,
				CategoriaManutencaoID: &categoriaID,
				CausaManutencaoID:     &causaID,
				AcaoManutencaoID:      &acaoID,
				LocalColetaID:         &local.ID,
				Created:               &now,
				Modified:              &now,
				Status:                &item.Status,
				UsuarioID:             &admin.ID,
				Inicio:                &inicio,
				Fim:                   &fim,
			}
			if err := db.Create(&manutencao).Error; err != nil {
				return err
			}
		}

		if err := garantirItensManutencao(db, manutencao, admin.ID, cat, now, index); err != nil {
			return err
		}
	}
	return nil
}

func garantirItensManutencao(db *gorm.DB, manutencao seedManutencao, usuarioID int, cat catalogo, now time.Time, index int) error {
	valores := []struct {
		Nome       string
		Descricao  string
		Valor      float64
		Quantidade float64
		Unidade    string
	}{
		{"Hora tecnica", "Tempo de atendimento tecnico", 180 + float64(index*12), 2 + float64(index), "hora"},
		{"Material aplicado", "Consumiveis e pequenas pecas", 95 + float64(index*18), 1, "item"},
	}
	for _, item := range valores {
		unidadeID := cat.Unidades[item.Unidade].ID
		var row seedValorManutencao
		if err := db.Where("manutencao_id = ? AND nome = ?", manutencao.ID, item.Nome).First(&row).Error; err == nil {
			row.Descricao = item.Descricao
			row.Valor = &item.Valor
			row.Quantidade = &item.Quantidade
			row.UnidadeID = &unidadeID
			row.UsuarioID = &usuarioID
			row.Modified = &now
			if err := db.Save(&row).Error; err != nil {
				return err
			}
			if err := garantirAnexoManutencao(db, manutencao.ID, row.ID, usuarioID, cat.TiposAnexos["Foto"].ID, now, item.Nome); err != nil {
				return err
			}
			continue
		}
		row = seedValorManutencao{
			Nome:         item.Nome,
			Descricao:    item.Descricao,
			ManutencaoID: &manutencao.ID,
			Valor:        &item.Valor,
			Quantidade:   &item.Quantidade,
			Created:      &now,
			Modified:     &now,
			UnidadeID:    &unidadeID,
			UsuarioID:    &usuarioID,
		}
		if err := db.Create(&row).Error; err != nil {
			return err
		}
		if err := garantirAnexoManutencao(db, manutencao.ID, row.ID, usuarioID, cat.TiposAnexos["Foto"].ID, now, item.Nome); err != nil {
			return err
		}
	}
	return nil
}

func garantirAnexoManutencao(db *gorm.DB, manutencaoID, valorID, usuarioID, tipoAnexoID int, now time.Time, sufixo string) error {
	nome := fmt.Sprintf("Anexo %s %d", sufixo, manutencaoID)
	url := fmt.Sprintf("https://assets.solar.local/manutencoes/%d/%s.pdf", manutencaoID, slug(sufixo))
	var anexo seedAnexo
	if err := db.Where("manutencao_id = ? AND nome = ?", manutencaoID, nome).First(&anexo).Error; err == nil {
		anexo.URL = url
		anexo.TipoAnexoID = &tipoAnexoID
		anexo.UsuarioID = &usuarioID
		anexo.Modified = &now
		if err := db.Save(&anexo).Error; err != nil {
			return err
		}
	} else {
		anexo = seedAnexo{
			Nome:         nome,
			URL:          url,
			ManutencaoID: &manutencaoID,
			TipoAnexoID:  &tipoAnexoID,
			UsuarioID:    &usuarioID,
			Created:      &now,
			Modified:     &now,
		}
		if err := db.Create(&anexo).Error; err != nil {
			return err
		}
	}
	var link seedAnexoValorManutencao
	if err := db.Where("anexo_id = ? AND valor_manutencao_id = ?", anexo.ID, valorID).First(&link).Error; err == nil {
		return nil
	}
	link = seedAnexoValorManutencao{
		AnexoID:           &anexo.ID,
		ValorManutencaoID: &valorID,
		UsuarioID:         &usuarioID,
		Created:           &now,
		Modified:          &now,
	}
	return db.Create(&link).Error
}

func garantirPermissoesVisuais(db *gorm.DB, usuario seedUsuario, local models.SolarLocalColeta, coletores []models.SolarColetor, virtuais []models.SolarColetorVirtual, paginas []seedPagina, now time.Time) error {
	if err := db.Where("usuario_id = ?", usuario.ID).Delete(&seedUsuarioColetorPermissao{}).Error; err != nil {
		return err
	}
	if err := db.Where("usuario_id = ?", usuario.ID).Delete(&seedUsuarioColetorVirtualPermissao{}).Error; err != nil {
		return err
	}
	if err := db.Where("usuario_id = ?", usuario.ID).Delete(&seedUsuarioPaginaPermissao{}).Error; err != nil {
		return err
	}

	ordemResumo := 1
	ordemMensal := 2
	ordemAnual := 3
	ordemTotal := 4
	coletorPerms := make([]seedUsuarioColetorPermissao, 0, len(coletores))
	for index, coletor := range coletores {
		ordem := index + 1
		agrupar := 0
		coletorPerms = append(coletorPerms, seedUsuarioColetorPermissao{
			UsuarioID:   &usuario.ID,
			ColetorID:   &coletor.ID,
			Ordem:       &ordem,
			OrdemResumo: &ordemResumo,
			OrdemDiario: &ordemResumo,
			OrdemMensal: &ordemMensal,
			OrdemAnual:  &ordemAnual,
			OrdemTotal:  &ordemTotal,
			Agrupar:     &agrupar,
			Created:     &now,
			Modified:    &now,
		})
	}
	if len(coletorPerms) > 0 {
		if err := db.Create(&coletorPerms).Error; err != nil {
			return err
		}
	}

	virtualPerms := make([]seedUsuarioColetorVirtualPermissao, 0, len(virtuais))
	for index, virtual := range virtuais {
		ordem := index + 1
		virtualPerms = append(virtualPerms, seedUsuarioColetorVirtualPermissao{
			UsuarioID:        &usuario.ID,
			ColetorVirtualID: &virtual.ID,
			Ordem:            &ordem,
			OrdemResumo:      &ordemResumo,
			OrdemDiario:      &ordemResumo,
			OrdemMensal:      &ordemMensal,
			OrdemAnual:       &ordemAnual,
			OrdemTotal:       &ordemTotal,
			Created:          &now,
			Modified:         &now,
		})
	}
	if len(virtualPerms) > 0 {
		if err := db.Create(&virtualPerms).Error; err != nil {
			return err
		}
	}

	pagePerms := make([]seedUsuarioPaginaPermissao, 0, len(paginas))
	editar := 0
	for _, pagina := range paginas {
		if pagina.LocalColetaID == nil || *pagina.LocalColetaID != local.ID {
			continue
		}
		pagePerms = append(pagePerms, seedUsuarioPaginaPermissao{
			UsuarioID: &usuario.ID,
			PaginaID:  &pagina.ID,
			Editar:    &editar,
			Created:   &now,
			Modified:  &now,
		})
	}
	if len(pagePerms) > 0 {
		if err := db.Create(&pagePerms).Error; err != nil {
			return err
		}
	}

	return nil
}

func ptrTime(value time.Time) *time.Time {
	return &value
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
