package config

import (
	"fmt"
	"log"
	"os"
	"sort"
	"strings"

	"github.com/joho/godotenv"
	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type DatabaseTarget struct {
	Name  string `json:"name"`
	Label string `json:"label"`
}

var (
	DB              *gorm.DB
	DBs             = map[string]*gorm.DB{}
	databaseTargets []DatabaseTarget
	defaultDBName   string
	multiDBMode     bool
)

func ConnectDB() {
	_ = godotenv.Load()

	driver := strings.ToLower(strings.TrimSpace(getenv("DB_DRIVER", "postgres")))
	switch driver {
	case "postgres_multi":
		connectMultiPostgres()
	default:
		connectSingle(driver)
	}
}

func connectSingle(driver string) {
	dialector, label, dbName := buildDialector(driver)

	db, err := gorm.Open(dialector, &gorm.Config{})
	if err != nil {
		log.Fatal("Erro ao conectar no banco: ", err)
	}

	DB = db
	DBs = map[string]*gorm.DB{}
	databaseTargets = nil
	multiDBMode = false

	if dbName == "" {
		dbName = label
	}
	defaultDBName = dbName
	DBs[dbName] = db
	databaseTargets = append(databaseTargets, DatabaseTarget{
		Name:  dbName,
		Label: getenv("POSTGRES_LABEL", dbName),
	})

	log.Printf("Banco de dados conectado! driver=%s db=%s\n", label, dbName)
}

func connectMultiPostgres() {
	adminDBName := getenv("POSTGRES_MULTI_DISCOVERY_DB", "postgres")
	adminDB, err := gorm.Open(postgres.Open(buildPostgresDSN(adminDBName)), &gorm.Config{})
	if err != nil {
		log.Fatal("Erro ao conectar no banco de descoberta: ", err)
	}

	type dbRow struct {
		Name string `gorm:"column:datname"`
	}

	pattern := getenv("POSTGRES_MULTI_PATTERN", "solar_usina_%")
	var rows []dbRow
	if err := adminDB.Raw("SELECT datname FROM pg_database WHERE datname LIKE ? ORDER BY datname", pattern).Scan(&rows).Error; err != nil {
		log.Fatal("Erro ao listar bancos de dados: ", err)
	}

	sqlDB, err := adminDB.DB()
	if err == nil {
		_ = sqlDB.Close()
	}

	if len(rows) == 0 {
		log.Fatal("Nenhum banco solar_usina encontrado para o modo postgres_multi")
	}

	DBs = map[string]*gorm.DB{}
	databaseTargets = make([]DatabaseTarget, 0, len(rows))
	multiDBMode = true

	for _, row := range rows {
		db, openErr := gorm.Open(postgres.Open(buildPostgresDSN(row.Name)), &gorm.Config{})
		if openErr != nil {
			log.Fatalf("Erro ao conectar no banco %s: %v", row.Name, openErr)
		}

		DBs[row.Name] = db
		databaseTargets = append(databaseTargets, DatabaseTarget{
			Name:  row.Name,
			Label: resolveDatabaseLabel(db, row.Name),
		})
	}

	sort.Slice(databaseTargets, func(i, j int) bool {
		return databaseTargets[i].Label < databaseTargets[j].Label
	})

	defaultDBName = getenv("POSTGRES_MULTI_DEFAULT_DB", databaseTargets[0].Name)
	if _, ok := DBs[defaultDBName]; !ok {
		defaultDBName = databaseTargets[0].Name
	}

	DB = DBs[defaultDBName]
	log.Printf("Banco de dados conectado! driver=postgres_multi dbs=%d default=%s\n", len(databaseTargets), defaultDBName)
}

func buildDialector(driver string) (gorm.Dialector, string, string) {
	switch driver {
	case "mysql":
		dbName := getenv("DB_NAME", "solar_teste")
		dsn := fmt.Sprintf("%s:%s@tcp(%s:3306)/%s?charset=utf8mb4&parseTime=True&loc=Local",
			getenv("DB_USER", "root"),
			getenv("DB_PASSWORD", ""),
			getenv("DB_HOST", "localhost"),
			dbName,
		)
		return mysql.Open(dsn), "mysql", dbName
	default:
		dbName := getenv("POSTGRES_DB", "solar_teste_post")
		if dsn := strings.TrimSpace(os.Getenv("POSTGRES_DSN")); dsn != "" {
			return postgres.Open(dsn), "postgres", dbName
		}
		return postgres.Open(buildPostgresDSN(dbName)), "postgres", dbName
	}
}

func buildPostgresDSN(dbName string) string {
	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s TimeZone=%s",
		getenv("POSTGRES_HOST", "localhost"),
		getenv("POSTGRES_PORT", "5432"),
		getenv("POSTGRES_USER", "postgres"),
		getenv("POSTGRES_PASSWORD", ""),
		dbName,
		getenv("POSTGRES_SSLMODE", "disable"),
		getenv("POSTGRES_TIMEZONE", "America/Sao_Paulo"),
	)
}

func resolveDatabaseLabel(db *gorm.DB, fallback string) string {
	type localRow struct {
		Nome string `gorm:"column:nome"`
	}

	var row localRow
	if err := db.Raw("SELECT nome FROM locais_coletas ORDER BY id LIMIT 1").Scan(&row).Error; err == nil && strings.TrimSpace(row.Nome) != "" {
		return row.Nome
	}

	return fallback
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

func ListDatabaseTargets() []DatabaseTarget {
	result := make([]DatabaseTarget, len(databaseTargets))
	copy(result, databaseTargets)
	return result
}

func GetDatabase(name string) *gorm.DB {
	if strings.TrimSpace(name) == "" {
		return DB
	}
	return DBs[name]
}

func DefaultDatabaseName() string {
	return defaultDBName
}

func IsMultiDBEnabled() bool {
	return multiDBMode
}

func ForEachDatabase(fn func(target DatabaseTarget, db *gorm.DB) error) error {
	for _, target := range databaseTargets {
		db := DBs[target.Name]
		if db == nil {
			continue
		}
		if err := fn(target, db); err != nil {
			return err
		}
	}
	return nil
}

func getenv(key, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}
