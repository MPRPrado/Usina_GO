# GoUsina

Sistema de monitoramento da **Usina Solar Padre Furusawa**, desenvolvido pelo **CEDEN — Centro de Desenvolvimento e Negócios da ETE FMC**.

## Tecnologias

### Backend
- [Go](https://golang.org/)
- [Gin](https://github.com/gin-gonic/gin) — router
- [GORM](https://gorm.io/) — ORM
- [MySQL](https://www.mysql.com/) — banco de dados
- [JWT](https://github.com/golang-jwt/jwt) — autenticação
- [bcrypt](https://pkg.go.dev/golang.org/x/crypto/bcrypt) — hash de senhas
- [Swagger](https://swagger.io/) — documentação

### Frontend
- [React](https://react.dev/)
- [Vite](https://vitejs.dev/)
- [Tailwind CSS](https://tailwindcss.com/)
- [Recharts](https://recharts.org/) — gráficos
- [jsPDF](https://github.com/parallax/jsPDF) — geração de relatórios PDF
- [Axios](https://axios-http.com/)

## Estrutura

```
Usina_Go/
├── config/         # Conexão com banco de dados
├── handlers/       # Handlers HTTP (inversores, medidas, auth, stats)
├── middleware/     # Middleware JWT
├── models/         # Models GORM
├── routes/         # Definição de rotas
├── frontend/       # Aplicação React
│   └── src/
│       ├── pages/  # LandingPage, Login, Dashboard, Admin, Graficos, Relatorio
│       ├── components/
│       ├── context/
│       └── services/
├── .env
└── main.go
```

## Instalação

### Backend

```bash
git clone https://github.com/seu-usuario/GoUsina.git
cd GoUsina
go mod download
```

Configure o `.env` na raiz:

```env
DB_USER=root
DB_PASSWORD=sua_senha
DB_HOST=localhost
DB_NAME=usina_solar
JWT_SECRET=sua_chave_secreta
CORS_ALLOW_ORIGINS=http://localhost:5173
```

Você pode copiar de `.env.example` para `.env` e ajustar os valores.

### Banco de dados

Execute o script SQL para criar as tabelas e popular os dados iniciais:

```sql
CREATE DATABASE IF NOT EXISTS usina_solar;
USE usina_solar;

CREATE TABLE inversores (
    id INT AUTO_INCREMENT PRIMARY KEY,
    nome VARCHAR(100) NOT NULL,
    localizacao VARCHAR(150) NOT NULL
);

CREATE TABLE medidas (
    id INT AUTO_INCREMENT PRIMARY KEY,
    inversor_id INT NOT NULL,
    potencia_kw DECIMAL(10,2) NOT NULL,
    geracao_kwh DECIMAL(12,2) NOT NULL,
    data DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_medidas_inversor FOREIGN KEY (inversor_id) REFERENCES inversores(id)
);

CREATE TABLE usuarios (
    id INT AUTO_INCREMENT PRIMARY KEY,
    email VARCHAR(150) NOT NULL UNIQUE,
    senha VARCHAR(255) NOT NULL,
    role ENUM('admin', 'user') NOT NULL DEFAULT 'user'
);
```

### Frontend

```bash
cd frontend
npm install
npm run dev
```

No frontend, crie `frontend/.env` a partir de `frontend/.env.example`:

```env
VITE_API_URL=http://localhost:8080
```

## Rodando

```bash
# Backend
go run main.go

# Frontend (em outro terminal)
cd frontend && npm run dev
```

- API: `http://localhost:8080`
- Frontend: `http://localhost:5173`
- Swagger: `http://localhost:8080/swagger/index.html`

## Usuários padrão

| Email | Senha | Role |
|-------|-------|------|
| admin@usina.com | admin | admin |
| user@usina.com | 123456 | user |

## Endpoints

### Públicos

| Método | Rota | Descrição |
|--------|------|-----------|
| POST | `/login` | Autenticação, retorna JWT |
| GET | `/stats` | Estatísticas públicas da usina |

### Inversores *(requer JWT)*

| Método | Rota | Descrição |
|--------|------|-----------|
| GET | `/inversores` | Lista todos |
| GET | `/inversores/:id` | Busca por ID |
| POST | `/inversores` | Cria novo *(admin)* |
| PUT | `/inversores/:id` | Atualiza *(admin)* |
| DELETE | `/inversores/:id` | Deleta *(admin)* |

### Medidas *(requer JWT)*

| Método | Rota | Descrição |
|--------|------|-----------|
| GET | `/medidas` | Lista todas |
| GET | `/medidas/:id` | Busca por ID |
| GET | `/medidas/inversor/:inversor_id` | Medidas de um inversor |
| POST | `/medidas` | Cria nova *(admin)* |
| PUT | `/medidas/:id` | Atualiza *(admin)* |
| DELETE | `/medidas/:id` | Deleta *(admin)* |

## Páginas

| Rota | Descrição | Acesso |
|------|-----------|--------|
| `/` | Landing page da usina | Público |
| `/login` | Login | Público |
| `/dashboard` | Dashboard com inversores e medidas | Autenticado |
| `/graficos` | Gráficos de geração e potência | Autenticado |
| `/relatorio` | Geração de relatório PDF | Autenticado |
| `/admin` | Painel de gerenciamento | Admin |

---

Desenvolvido pelo **CEDEN — ETE FMC**  
(35) 3473-3600 · ramal 635 · ceden@etefmc.com.br
