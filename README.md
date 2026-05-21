# GoUsina

Sistema de monitoramento de usinas solares com backend em Go e frontend em React.

Hoje o projeto está configurado para rodar com PostgreSQL por padrão e usa uma seed principal para popular a base de desenvolvimento com usinas, usuários, inversores, medições, gráficos e dados de relatório.

## Stack

### Backend
- Go
- Gin
- GORM
- PostgreSQL
- JWT
- Swagger

### Frontend
- React
- Vite
- Tailwind CSS
- Recharts
- jsPDF
- Axios

## Estrutura

```text
Usina_Go/
├── config/              # Conexão com banco e helpers de dialeto
├── docs/                # Swagger gerado
├── handlers/            # Regras HTTP da API
├── middleware/          # JWT e autorização por role
├── models/              # Models GORM e compatibilidade com o schema solar_teste
├── routes/              # Rotas do backend
├── scripts/
│   └── seed.go          # Seed principal do PostgreSQL
├── scripts_guardados/   # Seeds e scripts antigos arquivados
├── frontend/            # Aplicação React/Vite
│   ├── public/
│   └── src/
├── .env
├── .env.example
├── go.mod
├── main.go
└── README.md
```

## Banco de dados

O backend está preparado para usar PostgreSQL por padrão.

Base esperada no ambiente local:

- banco: `solar_teste_post`
- usuário padrão usado nos exemplos: `postgres`

Se você estiver começando do zero, importe primeiro o schema PostgreSQL e depois rode a seed principal.

## Configuração

Crie o arquivo `.env` na raiz a partir de `.env.example`.

Exemplo:

```env
DB_DRIVER=postgres
POSTGRES_HOST=localhost
POSTGRES_PORT=5432
POSTGRES_USER=postgres
POSTGRES_PASSWORD=sua_senha
POSTGRES_DB=solar_teste_post
POSTGRES_SSLMODE=disable
JWT_SECRET=sua_chave_super_secreta
CORS_ALLOW_ORIGINS=http://localhost:5173
```

No frontend, use `frontend/.env` com:

```env
VITE_API_URL=http://localhost:8080
```

## Instalação

### Backend

Na raiz do projeto:

```bash
go mod download
```

### Frontend

Dentro da pasta `frontend`:

```bash
npm install
```

## Seed de desenvolvimento

A seed principal do projeto está em:

- [C:\Users\Matheus Prado\Desktop\Usina_Go\scripts\seed.go](C:\Users\Matheus Prado\Desktop\Usina_Go\scripts\seed.go)

Para popular a base:

```bash
go run .\scripts\seed.go
```

Você também pode aumentar o volume de histórico com a variável `SEED_MONTHS`:

```powershell
$env:SEED_MONTHS=96
go run .\scripts\seed.go
```

Os scripts antigos foram mantidos separados em:

- [C:\Users\Matheus Prado\Desktop\Usina_Go\scripts_guardados](C:\Users\Matheus Prado\Desktop\Usina_Go\scripts_guardados)

## Como rodar

### Backend

Na raiz do projeto:

```bash
go run main.go
```

### Frontend

Em outro terminal:

```bash
cd frontend
npm run dev
```

## URLs locais

- Frontend: [http://localhost:5173](http://localhost:5173)
- API: [http://localhost:8080](http://localhost:8080)
- Swagger: [http://localhost:8080/swagger/index.html](http://localhost:8080/swagger/index.html)

## Usuários criados pela seed

### Administradores

| Nome | Login | Senha | Papel |
|---|---|---|---|
| Administrador Global | `admin@solar.local` | `admin123` | admin |
| Administrador CEDEN | `ceden@solar.local` | `ceden123` | admin |

### Operadores por usina

| Usina | Login | Senha |
|---|---|---|
| Usina Solar Padre Furusawa | `furusawa@solar.local` | `furusawa123` |
| Usina Teresina | `teresina@solar.local` | `teresina123` |
| Usina Bela Vista | `belavista@solar.local` | `belavista123` |
| Usina Loyola | `loyolausina@solar.local` | `loyola123` |
| Usina Serra Azul | `serraazul@solar.local` | `serraazul123` |
| Usina Santa Clara | `santaclara@solar.local` | `santaclara123` |

Observação:

- administradores veem tudo;
- operadores veem apenas os dados da usina vinculada.

## Funcionalidades principais

- login com JWT
- dashboard com inversores e medidas recentes
- gráficos de geração e potência
- relatório PDF por usina e instituição
- painel administrativo para inversores e medidas
- paginação no endpoint de medidas
- dados populados com histórico sintético para desenvolvimento

## Rotas principais

### Públicas

| Método | Rota | Descrição |
|---|---|---|
| `POST` | `/login` | autenticação |
| `GET` | `/stats` | estatísticas públicas |

### Protegidas

| Método | Rota | Descrição |
|---|---|---|
| `GET` | `/inversores` | lista inversores |
| `GET` | `/medidas` | lista medidas paginadas |
| `GET` | `/medidas/:id` | busca medida por ID |
| `GET` | `/medidas/inversor/:inversor_id` | medidas por inversor |
| `GET` | `/relatorios/opcoes` | opções de usina e instituição |
| `GET` | `/relatorios/mensais` | dados mensais do relatório |

### Protegidas e restritas a admin

| Método | Rota | Descrição |
|---|---|---|
| `POST` | `/inversores` | cria inversor |
| `PUT` | `/inversores/:id` | atualiza inversor |
| `DELETE` | `/inversores/:id` | remove inversor |
| `POST` | `/medidas` | cria medida |
| `PUT` | `/medidas/:id` | atualiza medida |
| `DELETE` | `/medidas/:id` | remove medida |

## Paginação de medidas

O endpoint `/medidas` aceita:

- `page`
- `limit`
- `local_coleta_id`
- `data_inicio`
- `data_fim`

E retorna os headers:

- `X-Total-Count`
- `X-Page`
- `X-Limit`

Exemplo:

```text
GET /medidas?page=1&limit=25
```

## Observações úteis

- O comando `npm run dev` deve ser executado dentro de `frontend/`, não na raiz.
- O projeto usa PostgreSQL por padrão, mas ainda preserva parte da compatibilidade de código com o schema legado.
- O relatório foi ajustado para PostgreSQL e hoje usa consultas compatíveis com `EXTRACT(YEAR ...)` e `EXTRACT(MONTH ...)`.

## Estado atual do projeto

O fluxo principal de desenvolvimento hoje é:

1. importar o banco PostgreSQL;
2. configurar `.env`;
3. rodar `go run .\scripts\seed.go`;
4. subir backend com `go run main.go`;
5. subir frontend com `cd frontend` e `npm run dev`.
