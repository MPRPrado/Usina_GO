package main

import (
	"GoUsina/config"
	"GoUsina/models"
	"fmt"
	"log"
	"math"
	"time"
)

type inversorSeed struct {
	Nome        string
	Localizacao string
	Peso        float64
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

func main() {
	config.ConnectDB()

	if err := config.DB.AutoMigrate(&models.RelatorioMensal{}); err != nil {
		log.Fatal("erro ao migrar tabela relatorio_mensais: ", err)
	}

	inversoresSeed := []inversorSeed{
		{Nome: "INV-01", Localizacao: "Setor Sudeste", Peso: 0.22},
		{Nome: "INV-02", Localizacao: "Setor Sul", Peso: 0.19},
		{Nome: "INV-03", Localizacao: "Subestacao Central", Peso: 0.21},
		{Nome: "INV-04", Localizacao: "Setor Leste", Peso: 0.20},
		{Nome: "INV-05", Localizacao: "Setor Leste", Peso: 0.18},
	}

	var inversores []models.Inversor
	for _, seed := range inversoresSeed {
		var inversor models.Inversor
		if err := config.DB.Where("nome = ?", seed.Nome).First(&inversor).Error; err != nil {
			inversor = models.Inversor{Nome: seed.Nome, Localizacao: seed.Localizacao}
			if err := config.DB.Create(&inversor).Error; err != nil {
				log.Fatal("erro ao criar inversor: ", err)
			}
		} else if inversor.Localizacao != seed.Localizacao {
			inversor.Localizacao = seed.Localizacao
			if err := config.DB.Save(&inversor).Error; err != nil {
				log.Fatal("erro ao atualizar inversor: ", err)
			}
		}
		inversores = append(inversores, inversor)
	}

	end := monthStart(time.Now())
	accInjected := 5050000.0
	accEconomy := 2659500.0
	accDeficit := 4261250.0
	climates := []string{"Ensolarado", "Parcialmente Nublado", "Nublado", "Chuvoso"}

	for offset := 119; offset >= 0; offset-- {
		month := end.AddDate(0, -offset, 0)
		days := daysInMonth(month)
		seasonal := 0.82 + ((math.Sin(float64(month.Month())/12*math.Pi*2-0.7)+1)/2)*0.36
		variation := 0.94 + float64((offset*11)%14)/100
		monthlyGeneration := round(85000 * seasonal * variation)
		projectedMonthly := round(monthlyGeneration * (1.22 + float64(offset%4)*0.035))
		realizedDaily := round(monthlyGeneration / float64(days))
		projectedDaily := round(projectedMonthly / float64(days))
		injected := round(math.Min(monthlyGeneration*0.15, 7700+float64(offset%8)*700))
		ponta := round(700 + float64(offset%4)*700)
		foraPonta := round(7700 + float64(offset%5)*700)
		consumptionTE := round(foraPonta + ponta)
		billWithout := round(23200 + float64((offset*371)%8400))
		economy := round(monthlyGeneration * 0.085)
		economyForecast := round(economy * (1.08 + float64(offset%3)*0.035))
		billWith := round(math.Max(billWithout-economy, 0))
		demandWithout := round(2100 + float64((offset*83)%760))
		demandWith := round(demandWithout + math.Max(0, math.Sin(float64(offset))*650))
		deficit := round(math.Max(demandWith-demandWithout, 0))
		co2 := round(monthlyGeneration * 0.0817)
		trees := round(co2 / 0.14)

		accInjected = round(accInjected + injected)
		accEconomy = round(accEconomy + economy)
		accDeficit = round(accDeficit + deficit)

		relatorio := models.RelatorioMensal{
			Mes:                         month,
			Cliente:                     "ETE FMC",
			NumeroCliente:               "3009019823",
			GeracaoDiariaProjetada:      projectedDaily,
			GeracaoDiariaRealizada:      realizedDaily,
			GeracaoMensalProjetada:      projectedMonthly,
			GeracaoMensalRealizada:      monthlyGeneration,
			EnergiaInjetada:             injected,
			EnergiaInjetadaAcumulada:    accInjected,
			ConsumoForaPonta:            foraPonta,
			ConsumoPonta:                ponta,
			ConsumoTotalTE:              consumptionTE,
			SaldoGeracao:                0,
			FaturaComGeracao:            billWith,
			FaturaSemGeracao:            billWithout,
			Economia:                    economy,
			EconomiaPrevisao:            economyForecast,
			EconomiaAcumulada:           accEconomy,
			EconomiaAcumuladaPrevisao:   round(accEconomy * 1.04),
			DemandaComGeracao:           demandWith,
			DemandaSemGeracao:           demandWithout,
			DeficitDemanda:              deficit,
			DeficitDemandaAcumulada:     accDeficit,
			ReducaoCO2:                  co2,
			NumeroArvores:               trees,
			ClimaPredominante:           climates[offset%len(climates)],
			ClimaPredominantePercentual: round(32 + float64((offset*7)%28)),
		}

		if err := config.DB.Where("mes = ?", month).Assign(relatorio).FirstOrCreate(&relatorio).Error; err != nil {
			log.Fatal("erro ao gravar relatorio mensal: ", err)
		}

		for day := 1; day <= days; day++ {
			date := time.Date(month.Year(), month.Month(), day, 12, 0, 0, 0, time.Local)
			dayFactor := 0.72 + ((math.Sin(float64(day)/float64(days)*math.Pi)+1)/2)*0.56
			totalDayGeneration := monthlyGeneration / float64(days) * dayFactor

			for i, inversor := range inversores {
				weight := inversoresSeed[i].Peso
				geracao := round(totalDayGeneration * weight)
				potencia := round(geracao / 5.4)
				var medida models.Medida
				queryDate := date.Format("2006-01-02")
				err := config.DB.Where("inversor_id = ? AND DATE(data) = ?", inversor.ID, queryDate).First(&medida).Error
				if err != nil {
					medida = models.Medida{InversorID: inversor.ID, PotenciaKW: potencia, GeracaoKWH: geracao, Data: date}
					if err := config.DB.Create(&medida).Error; err != nil {
						log.Fatal("erro ao criar medida: ", err)
					}
					continue
				}
				medida.PotenciaKW = potencia
				medida.GeracaoKWH = geracao
				medida.Data = date
				if err := config.DB.Save(&medida).Error; err != nil {
					log.Fatal("erro ao atualizar medida: ", err)
				}
			}
		}
	}

	fmt.Println("Seed concluido: 120 meses (10 anos) de relatorio mensal e medidas diarias gerados/atualizados.")
}
