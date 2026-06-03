package main

import (
	"GoUsina/config"
	"GoUsina/scripts_guardados/seeddata"
	"log"
	"os"
	"strings"

	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	_ = godotenv.Load()

	if strings.EqualFold(strings.TrimSpace(os.Getenv("SEED_MODE")), "per_usina") {
		if err := seedPerUsina(); err != nil {
			log.Fatal(err)
		}
		return
	}

	config.ConnectDB()
	if err := seeddata.Run(config.DB, seeddata.Config{
		Label:  "Seed postgres principal",
		Usinas: parseUsinasEnv(),
	}); err != nil {
		log.Fatal(err)
	}
}

func seedPerUsina() error {
	adminDB, err := openPostgresDB("postgres")
	if err != nil {
		return err
	}
	defer closeDB(adminDB)

	type row struct {
		Name string `gorm:"column:datname"`
	}

	var databases []row
	if err := adminDB.Raw("SELECT datname FROM pg_database WHERE datname LIKE 'solar_usina_%' ORDER BY datname").Scan(&databases).Error; err != nil {
		return err
	}

	allowed := map[string]struct{}{
		"solar_usina_pe_furusawa": {},
		"solar_usina_bela_vista":  {},
		"solar_usina_teresina":    {},
	}

	for _, dbRow := range databases {
		if _, ok := allowed[dbRow.Name]; !ok {
			continue
		}

		usinaNome := mapDatabaseToUsina(dbRow.Name)
		if usinaNome == "" {
			log.Printf("pulando %s: sem mapeamento de usina\n", dbRow.Name)
			continue
		}

		db, err := openPostgresDB(dbRow.Name)
		if err != nil {
			return err
		}

		err = seeddata.Run(db, seeddata.Config{
			Label:  "Seed por usina: " + dbRow.Name,
			Usinas: []string{usinaNome},
		})
		closeDB(db)
		if err != nil {
			return err
		}
	}

	return nil
}

func parseUsinasEnv() []string {
	raw := strings.TrimSpace(os.Getenv("SEED_USINAS"))
	if raw == "" {
		return nil
	}

	parts := strings.Split(raw, ",")
	usinas := make([]string, 0, len(parts))
	for _, part := range parts {
		value := strings.TrimSpace(part)
		if value != "" {
			usinas = append(usinas, value)
		}
	}

	return usinas
}

func openPostgresDB(dbName string) (*gorm.DB, error) {
	dsn := strings.TrimSpace(os.Getenv("POSTGRES_DSN"))
	if dsn == "" {
		dsn = strings.Join([]string{
			"host=" + getenv("POSTGRES_HOST", "localhost"),
			"port=" + getenv("POSTGRES_PORT", "5432"),
			"user=" + getenv("POSTGRES_USER", "postgres"),
			"password=" + getenv("POSTGRES_PASSWORD", ""),
			"dbname=" + dbName,
			"sslmode=" + getenv("POSTGRES_SSLMODE", "disable"),
			"TimeZone=" + getenv("POSTGRES_TIMEZONE", "America/Sao_Paulo"),
		}, " ")
	}

	return gorm.Open(postgres.Open(dsn), &gorm.Config{})
}

func closeDB(db *gorm.DB) {
	if db == nil {
		return
	}
	sqlDB, err := db.DB()
	if err == nil {
		_ = sqlDB.Close()
	}
}

func mapDatabaseToUsina(dbName string) string {
	name := strings.ToLower(strings.TrimSpace(dbName))

	switch {
	case strings.Contains(name, "teresina"):
		return "Usina Teresina"
	case strings.Contains(name, "bela_vista"):
		return "Usina Bela Vista"
	case strings.Contains(name, "pe_furusawa"):
		return "Usina Solar Padre Furusawa"
	case strings.Contains(name, "furusawa"):
		return "Usina Solar Padre Furusawa"
	case strings.Contains(name, "ete_fmc"):
		return "Usina Solar Padre Furusawa"
	default:
		return ""
	}
}

func getenv(key, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}
