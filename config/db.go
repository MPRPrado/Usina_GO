package config

import (
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/joho/godotenv"
	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDB() {
	_ = godotenv.Load()

	driver := strings.ToLower(strings.TrimSpace(getenv("DB_DRIVER", "postgres")))
	dialector, label := buildDialector(driver)

	db, err := gorm.Open(dialector, &gorm.Config{})
	if err != nil {
		log.Fatal("Erro ao conectar no banco: ", err)
	}

	DB = db
	log.Printf("Banco de dados conectado! driver=%s\n", label)
}

func buildDialector(driver string) (gorm.Dialector, string) {
	switch driver {
	case "mysql":
		dsn := fmt.Sprintf("%s:%s@tcp(%s:3306)/%s?charset=utf8mb4&parseTime=True&loc=Local",
			getenv("DB_USER", "root"),
			getenv("DB_PASSWORD", ""),
			getenv("DB_HOST", "localhost"),
			getenv("DB_NAME", "solar_teste"),
		)
		return mysql.Open(dsn), "mysql"
	default:
		if dsn := strings.TrimSpace(os.Getenv("POSTGRES_DSN")); dsn != "" {
			return postgres.Open(dsn), "postgres"
		}
		dsn := fmt.Sprintf(
			"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s TimeZone=%s",
			getenv("POSTGRES_HOST", "localhost"),
			getenv("POSTGRES_PORT", "5432"),
			getenv("POSTGRES_USER", "postgres"),
			getenv("POSTGRES_PASSWORD", ""),
			getenv("POSTGRES_DB", "solar_teste_post"),
			getenv("POSTGRES_SSLMODE", "disable"),
			getenv("POSTGRES_TIMEZONE", "America/Sao_Paulo"),
		)
		return postgres.Open(dsn), "postgres"
	}
}

func CurrentDialect() string {
	if DB == nil || DB.Dialector == nil {
		return ""
	}
	return strings.ToLower(DB.Dialector.Name())
}

func UnixTimestampExpr(column string) string {
	switch CurrentDialect() {
	case "postgres":
		return fmt.Sprintf("CASE WHEN %s IS NULL THEN NULL WHEN %s > 9999999999 THEN TO_TIMESTAMP(%s / 1000.0) ELSE TO_TIMESTAMP(%s) END", column, column, column, column)
	default:
		return fmt.Sprintf("CASE WHEN %s IS NULL THEN NULL WHEN %s > 9999999999 THEN FROM_UNIXTIME(%s / 1000) ELSE FROM_UNIXTIME(%s) END", column, column, column, column)
	}
}

func YearExpr(expr string) string {
	switch CurrentDialect() {
	case "postgres":
		return fmt.Sprintf("EXTRACT(YEAR FROM %s)::int", expr)
	default:
		return fmt.Sprintf("YEAR(%s)", expr)
	}
}

func MonthExpr(expr string) string {
	switch CurrentDialect() {
	case "postgres":
		return fmt.Sprintf("EXTRACT(MONTH FROM %s)::int", expr)
	default:
		return fmt.Sprintf("MONTH(%s)", expr)
	}
}

func getenv(key, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}
