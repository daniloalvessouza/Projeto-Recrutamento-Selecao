# Backend - Recrutamento & Seleção

API REST em Go (`Gin` + `GORM`) para autenticação, vagas, candidaturas e etapas do processo seletivo.

## Sumário

- [Visão Geral](#visão-geral)
- [Stack](#stack)
- [Variáveis de Ambiente](#variáveis-de-ambiente)
- [Migrações e Seed](#migrações-e-seed)
- [Execução Local (Sem Docker)](#execução-local-sem-docker)
- [Execução com Docker Compose](#execução-com-docker-compose)
- [Documentação da API](#documentação-da-api)
- [Endpoints Principais](#endpoints-principais)
- [Arquitetura (Fluxo)](#arquitetura-fluxo)
- [Sequência de Negócio (Vaga -> Candidatura -> Etapa)](#sequência-de-negócio-vaga---candidatura---etapa)
- [Paginação](#paginação)
- [Qualidade e Testes](#qualidade-e-testes)

## Visão Geral

- **Módulo**: API do sistema
- **Responsabilidade**: autenticação, regras de negócio e persistência
- **Documentação relacionada**: `../README.md` e `../frontend/README.md`

## Stack

- Go 1.22
- Gin
- GORM
- PostgreSQL

## Variáveis de Ambiente

Copie `backend/.env.example` para `backend/.env`.

| Variável | Descrição | Padrão |
|---|---|---|
| `APP_PORT` | Porta HTTP da API | `8080` |
| `DB_HOST` | Host do PostgreSQL | `localhost` |
| `DB_PORT` | Porta do PostgreSQL | `5432` |
| `DB_USER` | Usuário do banco | `postgres` |
| `DB_PASSWORD` | Senha do banco | `postgres` |
| `DB_NAME` | Nome do banco | `recrutamento` |
| `JWT_SECRET` | Chave de assinatura JWT | `troque-esta-chave` |
| `CORS_ORIGIN` | Origem permitida no CORS | `http://localhost:5173` |
| `COOKIE_NAME` | Nome do cookie de autenticação | `recrutamento_token` |
| `COOKIE_SECURE` | Cookie apenas via HTTPS (`true/false`) | `false` |
| `RATE_LIMIT_ENABLED` | Ativa/desativa rate limit global da API | `true` |
| `RATE_LIMIT_REQUESTS` | Máximo de requisições por janela e por IP | `120` |
| `RATE_LIMIT_WINDOW_SECONDS` | Janela do rate limit em segundos | `60` |
| `SEED_ENABLED` | Popula dados de exemplo ao iniciar (`true/false`) | `false` |

## Migrações e Seed

### Migrações

As migrações são **versionadas com [`gormigrate`](https://github.com/go-gormigrate/gormigrate)** e executadas automaticamente ao iniciar o backend.

- Localizadas em `internal/database/migrations.go`.
- Cada migração tem um ID único (ex: `2026040101_create_users`).
- O estado é persistido na tabela `migrations` do banco — ao reiniciar, só novas migrações são aplicadas.
- Rollback disponível via `migration.RollbackLast()`.

### Seed

Controlado por `SEED_ENABLED` (default `false`; no Docker Compose dev está `true`).

Quando ativo, cria os seguintes dados **de forma idempotente** (seguro reiniciar, não duplica):

| Perfil | E-mail | Senha |
|---|---|---|
| Recrutador | `recruiter@demo.com` | `demo123456` |
| Candidato | `candidate@demo.com` | `demo123456` |

- **5 vagas** criadas pelo recrutador de demo.
- **3 candidaturas** do candidato de demo, nos estágios `aplicado`, `triagem` e `entrevista`.

Para ativar localmente:

```dotenv
# backend/.env
SEED_ENABLED=true
```

## Execução Local (Sem Docker)

```powershell
Set-Location "c:\Users\Danilo Alves de Souz\Projeto-Recrutamento-Selecao\backend"
go mod tidy
go run .
```

API em `http://localhost:8080`.

## Execução com Docker Compose

Na raiz do projeto:

```powershell
Set-Location "c:\Users\Danilo Alves de Souz\Projeto-Recrutamento-Selecao"
docker compose --profile dev up --build
```

No compose atual, backend é publicado em `http://localhost:8081`.

## Documentação da API

- Swagger UI: `GET /docs`
- OpenAPI YAML: `GET /docs/openapi.yaml`
- Healthcheck: `GET /health`

## Endpoints Principais

Autenticação:
- `POST /api/auth/register` (cria conta e envia código de verificação para o e-mail)
- `POST /api/auth/verify-email` (valida `email` + `code` antes do primeiro login)
- `POST /api/auth/resend-verification` (reenvia código de verificação)
- `POST /api/auth/login`
- `POST /api/auth/logout`
- `GET /api/auth/me`

Vagas:
- `GET /api/vacancies`
- `GET /api/vacancies/:id`
- `POST /api/vacancies`
- `GET /api/users/me/vacancies`

Candidaturas:
- `POST /api/vacancies/:id/apply`
- `GET /api/users/me/applications`
- `GET /api/users/me/vacancies/:id/applications`
- `PATCH /api/applications/:id/status`

## Arquitetura (Fluxo)

```mermaid
flowchart TD
  A[Cliente HTTP / Frontend] --> B[Router Gin]
  B --> C[Auth Middleware]
  C --> D[Handlers]
  D --> E[GORM]
  E --> F[(PostgreSQL)]
  D --> G[Swagger Static Docs /docs]
  B --> H[Healthcheck /health]
```

## Sequência de Negócio (Vaga -> Candidatura -> Etapa)

```mermaid
sequenceDiagram
  participant R as Recrutador
  participant C as Candidato
  participant API as Backend API
  participant DB as PostgreSQL

  R->>API: POST /api/vacancies
  API->>DB: Cria vaga (created_by_id)
  DB-->>API: vacancy_id
  API-->>R: 201 vacancy

  C->>API: POST /api/vacancies/:id/apply
  API->>DB: Cria candidatura (status=aplicado)
  DB-->>API: application_id
  API-->>C: 201 application

  R->>API: PATCH /api/applications/:id/status (entrevista)
  API->>DB: Atualiza status da candidatura
  DB-->>API: status atualizado
  API-->>R: 200 application atualizado

  C->>API: GET /api/users/me/applications
  API->>DB: Busca candidaturas do candidato
  DB-->>API: lista com status atual
  API-->>C: 200 applications
```

## Paginação

Listagens aceitam `page` e `pageSize` (máximo `50`) e retornam:

```json
{
  "pagination": {
    "page": 1,
    "pageSize": 10,
    "total": 0,
    "totalPages": 1
  }
}
```

## Qualidade e Testes

- Logs HTTP em JSON são emitidos com `request_id` no header `X-Request-ID`.
- Rate limiting responde `429` com headers `X-RateLimit-*` e `Retry-After`.

```powershell
Set-Location "c:\Users\Danilo Alves de Souz\Projeto-Recrutamento-Selecao\backend"
go test ./...
```

Se você não tiver Go instalado localmente:

```powershell
Set-Location "c:\Users\Danilo Alves de Souz\Projeto-Recrutamento-Selecao\backend"
docker run --rm -v "${PWD}:/app" -w /app golang:1.22-alpine sh -c "go test ./..."
```