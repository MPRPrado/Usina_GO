# GoUsina API

API de monitoramento de usina solar construída com Golang.

## Tecnologias

- [Go](https://golang.org/)
- [Gin](https://github.com/gin-gonic/gin) — router
- [GORM](https://gorm.io/) — ORM
- [MySQL](https://www.mysql.com/) — banco de dados
- [Swagger](https://swagger.io/) — documentação

## Instalação

```bash
git clone https://github.com/seu-usuario/GoUsina.git
cd GoUsina
go mod download
```

Configure o arquivo `.env` na raiz do projeto:

```env
DB_USER=root
DB_PASSWORD=sua_senha
DB_HOST=localhost
DB_NAME=usina_solar
```

## Rodando

```bash
go run main.go
```

A API estará disponível em `http://localhost:8080`.

## Documentação

Acesse o Swagger em `http://localhost:8080/swagger/index.html`.

## Endpoints

### Inversores

| Método | Rota | Descrição |
|--------|------|-----------|
| GET | `/inversores` | Lista todos |
| GET | `/inversores/:id` | Busca por ID |
| POST | `/inversores` | Cria novo |
| PUT | `/inversores/:id` | Atualiza |
| DELETE | `/inversores/:id` | Deleta |

### Medidas

| Método | Rota | Descrição |
|--------|------|-----------|
| GET | `/medidas` | Lista todas |
| GET | `/medidas/:id` | Busca por ID |
| GET | `/medidas/inversor/:inversor_id` | Medidas de um inversor |
| POST | `/medidas` | Cria nova |
| PUT | `/medidas/:id` | Atualiza |
| DELETE | `/medidas/:id` | Deleta |
