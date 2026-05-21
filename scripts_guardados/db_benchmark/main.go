package main

import (
	"database/sql"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	_ "github.com/go-sql-driver/mysql"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/joho/godotenv"
)

type benchQuery struct {
	Name   string `json:"name"`
	SQL    string `json:"-"`
	Kind   string `json:"-"`
	Result string `json:"result"`
	Ms     int64  `json:"ms"`
}

type benchResult struct {
	Engine     string       `json:"engine"`
	Database   string       `json:"database"`
	Iterations int          `json:"iterations"`
	StartedAt  time.Time    `json:"started_at"`
	FinishedAt time.Time    `json:"finished_at"`
	TotalMs    int64        `json:"total_ms"`
	Queries    []benchQuery `json:"queries"`
	Success    bool         `json:"success"`
}

func main() {
	_ = godotenv.Load()

	engine := flag.String("engine", "mysql", "mysql or postgres")
	iterations := flag.Int("iterations", 3, "how many times to execute each query")
	jsonOnly := flag.Bool("json", false, "emit json only")
	flag.Parse()

	db, databaseName, err := connect(strings.ToLower(strings.TrimSpace(*engine)))
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatal(err)
	}

	queries := buildQueries()
	started := time.Now()
	result := benchResult{
		Engine:     strings.ToLower(*engine),
		Database:   databaseName,
		Iterations: *iterations,
		StartedAt:  started,
		Success:    true,
		Queries:    make([]benchQuery, 0, len(queries)),
	}

	totalStart := time.Now()
	for _, query := range queries {
		runStart := time.Now()
		resultValue := ""
		for i := 0; i < *iterations; i++ {
			value, execErr := executeQuery(db, query)
			if execErr != nil {
				log.Fatalf("query %s failed: %v", query.Name, execErr)
			}
			resultValue = value
		}
		query.Result = resultValue
		query.Ms = time.Since(runStart).Milliseconds()
		result.Queries = append(result.Queries, query)
	}
	result.TotalMs = time.Since(totalStart).Milliseconds()
	result.FinishedAt = time.Now()

	encoded, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		log.Fatal(err)
	}

	if *jsonOnly {
		fmt.Println(string(encoded))
		return
	}

	fmt.Println(string(encoded))
}

func connect(engine string) (*sql.DB, string, error) {
	switch engine {
	case "mysql":
		user := getenv("DB_USER", "root")
		password := getenv("DB_PASSWORD", "123456")
		host := getenv("DB_HOST", "localhost")
		database := getenv("DB_NAME", "solar_teste")
		dsn := fmt.Sprintf("%s:%s@tcp(%s:3306)/%s?charset=utf8mb4&parseTime=true&loc=Local", user, password, host, database)
		db, err := sql.Open("mysql", dsn)
		return db, database, err
	case "postgres":
		if dsn := os.Getenv("POSTGRES_DSN"); dsn != "" {
			db, err := sql.Open("pgx", dsn)
			return db, getenv("POSTGRES_DB", "solar_teste_post"), err
		}
		host := getenv("POSTGRES_HOST", "localhost")
		port := getenv("POSTGRES_PORT", "5432")
		user := getenv("POSTGRES_USER", "postgres")
		password := getenv("POSTGRES_PASSWORD", "123456")
		database := getenv("POSTGRES_DB", "solar_teste_post")
		dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s TimeZone=America/Sao_Paulo", host, port, user, password, database, getenv("POSTGRES_SSLMODE", "disable"))
		db, err := sql.Open("pgx", dsn)
		return db, database, err
	default:
		return nil, "", fmt.Errorf("engine invalido: %s", engine)
	}
}

func getenv(key, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}

func buildQueries() []benchQuery {
	return []benchQuery{
		{Name: "count_coletas", SQL: "SELECT COUNT(*) FROM coletas", Kind: "scalar"},
		{Name: "count_coletas_virtuais", SQL: "SELECT COUNT(*) FROM coletas_virtuais", Kind: "scalar"},
		{Name: "count_climas", SQL: "SELECT COUNT(*) FROM climas", Kind: "scalar"},
		{Name: "count_leituras", SQL: "SELECT COUNT(*) FROM leituras", Kind: "scalar"},
		{Name: "count_referencias", SQL: "SELECT COUNT(*) FROM referencias", Kind: "scalar"},
		{Name: "sum_coletas_maximo", SQL: "SELECT COALESCE(SUM(maximo), 0) FROM coletas", Kind: "scalar"},
		{Name: "sum_coletas_virtuais_valor", SQL: "SELECT COALESCE(SUM(valor), 0) FROM coletas_virtuais", Kind: "scalar"},
		{Name: "join_coletas_coletores", SQL: "SELECT COUNT(*) FROM coletas c JOIN coletores col ON col.id = c.coletor_id", Kind: "scalar"},
		{Name: "join_virtual_local", SQL: "SELECT COUNT(*) FROM coletas_virtuais cv JOIN coletores_virtuais v ON v.id = cv.coletor_virtual_id JOIN locais_coletas l ON l.id = v.local_coleta_id", Kind: "scalar"},
		{Name: "group_coletas_por_usina", SQL: "SELECT l.nome, COUNT(*) AS total FROM coletas c JOIN coletores col ON col.id = c.coletor_id JOIN locais_coletas l ON l.id = col.local_coleta_id GROUP BY l.nome ORDER BY total DESC", Kind: "rows"},
		{Name: "group_virtual_por_instituicao", SQL: "SELECT v.cliente, COUNT(*) AS total FROM coletas_virtuais cv JOIN coletores_virtuais v ON v.id = cv.coletor_virtual_id GROUP BY v.cliente ORDER BY total DESC", Kind: "rows"},
		{Name: "join_dashboard_layout", SQL: "SELECT COUNT(*) FROM graficos g JOIN grupos gr ON gr.id = g.grupo_id JOIN paginas p ON p.id = g.pagina_id", Kind: "scalar"},
		{Name: "join_manutencao_assets", SQL: "SELECT COUNT(*) FROM anexos a JOIN anexos_valores_manutencoes avm ON avm.anexo_id = a.id JOIN valores_manutencoes vm ON vm.id = avm.valor_manutencao_id JOIN manutencoes m ON m.id = vm.manutencao_id", Kind: "scalar"},
		{Name: "group_eventos_alarmes", SQL: "SELECT e.nome, COUNT(a.id) AS total FROM eventos e LEFT JOIN alarmes a ON a.evento_id = e.id GROUP BY e.nome ORDER BY total DESC", Kind: "rows"},
	}
}

func executeQuery(db *sql.DB, query benchQuery) (string, error) {
	switch query.Kind {
	case "scalar":
		var value any
		if err := db.QueryRow(query.SQL).Scan(&value); err != nil {
			return "", err
		}
		return fmt.Sprintf("%v", value), nil
	case "rows":
		rows, err := db.Query(query.SQL)
		if err != nil {
			return "", err
		}
		defer rows.Close()

		count := 0
		sample := make([]string, 0, 3)
		for rows.Next() {
			var label string
			var total any
			if err := rows.Scan(&label, &total); err != nil {
				return "", err
			}
			if len(sample) < 3 {
				sample = append(sample, fmt.Sprintf("%s=%v", label, total))
			}
			count++
		}
		if err := rows.Err(); err != nil {
			return "", err
		}
		return fmt.Sprintf("rows=%d sample=[%s]", count, strings.Join(sample, ", ")), nil
	default:
		return "", fmt.Errorf("query kind invalido: %s", query.Kind)
	}
}
