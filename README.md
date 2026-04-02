# Projeto Recrutamento & Seleção

[![CI](https://github.com/OWNER/REPO/actions/workflows/ci.yml/badge.svg)](https://github.com/OWNER/REPO/actions/workflows/ci.yml)

Sistema full stack para gestão de vagas, candidaturas e etapas de seleção com backend em Go e frontend em React.

## Sumário

- [Visão Geral](#visão-geral)
- [Documentação por Módulo](#documentação-por-módulo)
- [Execução Rápida (Docker)](#execução-rápida-docker)
- [Migrações e Seed](#migrações-e-seed)
- [Funcionalidades Entregues](#funcionalidades-entregues)
- [Endpoints Principais](#endpoints-principais)
- [Arquitetura (Fluxo)](#arquitetura-fluxo)
- [Sequência de Sessão (Login)](#sequência-de-sessão-login)
- [Paginação](#paginação)
- [Qualidade e Padronização](#qualidade-e-padronização)
- [Troubleshooting Rápido](#troubleshooting-rápido)
- [Roadmap](#roadmap)

## Visão Geral

- **Backend**: Go + Gin + GORM + PostgreSQL
- **Frontend**: React + TypeScript + Vite + Axios
- **Autenticação**: sessão com cookie `httpOnly`
- **Qualidade**: CI com testes/lint/build + hooks locais de commit

## Documentação por Módulo

- **Backend**: veja `backend/README.md`
- **Frontend**: veja `frontend/README.md`

## Execução Rápida (Docker)

Modo desenvolvimento:

```powershell
Set-Location "c:\Users\Danilo Alves de Souz\Projeto-Recrutamento-Selecao"
docker compose --profile dev up --build
```

Modo produção (frontend em preview):

```powershell
Set-Location "c:\Users\Danilo Alves de Souz\Projeto-Recrutamento-Selecao"
docker compose --profile prod up --build
```

Endpoints após subir:

- Frontend: `http://localhost:5173`
- Backend API: `http://localhost:8081/api`
- Swagger: `http://localhost:8081/docs`
- PostgreSQL: `localhost:5432`

Parar serviços:

```powershell
Set-Location "c:\Users\Danilo Alves de Souz\Projeto-Recrutamento-Selecao"
docker compose --profile dev down
```

Remover também volumes:

```powershell
Set-Location "c:\Users\Danilo Alves de Souz\Projeto-Recrutamento-Selecao"
docker compose down -v
```

## Migrações e Seed

### Migrações

As migrações são **versionadas com `gormigrate`** e rodam automaticamente ao iniciar o backend — não é necessário nenhum comando manual.

Cada migração possui um ID único (ex: `2026040101_create_users`) e é registrada na tabela `migrations` do banco. Ao reiniciar, só as migrações novas são aplicadas.

### Seed (dados de exemplo)

Controlado pela variável `SEED_ENABLED`:

| Ambiente | Valor padrão |
|---|---|
| Docker Compose dev | `true` (ativado no `docker-compose.yml`) |
| Local sem Docker | `false` |

Quando ativado, o seed cria os seguintes dados **de forma idempotente** (não duplica ao reiniciar):

**Usuários de demo:**

| Perfil | E-mail | Senha |
|---|---|---|
| Recrutador | `recruiter@demo.com` | `demo123456` |
| Candidato | `candidate@demo.com` | `demo123456` |

**Vagas criadas:** 5 vagas com títulos e modelos de trabalho variados.

**Candidaturas criadas:** candidato de demo já aplicado às 3 primeiras vagas, nos estágios `aplicado`, `triagem` e `entrevista`.

Para ativar localmente (sem Docker), adicione em `backend/.env`:

```dotenv
SEED_ENABLED=true
```

## Funcionalidades Entregues

- Cadastro e login com `email` e `senha`
- Persistência de sessão após refresh
- Bloqueio de acesso a login/registro quando autenticado
- Busca de vagas com paginação
- Cadastro de vagas
- Candidatura em vagas
- Painel com `Minhas vagas` e `Minhas candidaturas`
- Gestão de etapas do processo (`aplicado`, `triagem`, `entrevista`, `teste`, `oferta`, `aprovado`, `reprovado`)

## Endpoints Principais

- `POST /api/auth/register`
- `POST /api/auth/login`
- `POST /api/auth/logout`
- `GET /api/auth/me`
- `GET /api/vacancies`
- `GET /api/vacancies/:id`
- `POST /api/vacancies`
- `POST /api/vacancies/:id/apply`
- `GET /api/users/me/vacancies`
- `GET /api/users/me/applications`
- `GET /api/users/me/vacancies/:id/applications`
- `PATCH /api/applications/:id/status`

## Arquitetura (Fluxo)

```mermaid
flowchart LR
	U[Usuário no Navegador] --> F[Frontend React + Vite]
	F -->|Axios withCredentials| B[Backend Go + Gin]
	B -->|GORM| D[(PostgreSQL)]
	B -->|Cookie httpOnly| U
	U -->|/docs| S[Swagger UI]
	S -->|/docs/openapi.yaml| B
```

| Etapa | Origem | Destino | Detalhe |
|---|---|---|---|
| 1 | Navegador | Frontend (`React + Vite`) | Usuário acessa login, dashboard, vagas e candidaturas |
| 2 | Frontend (`Axios`) | Backend (`Gin`) | Requisições para `/api/*` com `withCredentials` |
| 3 | Backend Auth | Cookie `httpOnly` | Sessão autenticada via cookie seguro (`SameSite=Lax`) |
| 4 | Backend Handlers | PostgreSQL (`GORM`) | Persistência de usuários, vagas e candidaturas |
| 5 | Backend | Frontend | Retorno JSON com dados e paginação (`pagination`) |
| 6 | Dev/Ops | Backend Docs | Swagger em `/docs` e healthcheck em `/health` |

Resumo arquitetural:

- **Frontend** concentra experiência do usuário e proteção de rotas.
- **Backend** centraliza regras de negócio, autorização e etapas do processo seletivo.
- **Banco** mantém persistência transacional dos dados do recrutamento.
- **Infra local** é orquestrada com `docker compose` (`dev` e `prod`).

## Sequência de Sessão (Login)

```mermaid
sequenceDiagram
	participant U as Usuário
	participant F as Frontend
	participant B as Backend
	participant D as PostgreSQL

	U->>F: Preenche email/senha
	F->>B: POST /api/auth/login
	B->>D: Busca usuário + valida senha
	D-->>B: Usuário válido
	B-->>F: 200 + Set-Cookie httpOnly
	F->>B: GET /api/auth/me (withCredentials)
	B-->>F: Dados do usuário autenticado
	U->>F: Atualiza página
	F->>B: GET /api/auth/me (cookie reaproveitado)
	B-->>F: Sessão preservada
	U->>F: Logout
	F->>B: POST /api/auth/logout
	B-->>F: Cookie expirado
```

## Paginação

Listagens aceitam `page` e `pageSize` (máximo `50`) e retornam metadados em `pagination`.

## Qualidade e Padronização

- **CI** (`.github/workflows/ci.yml`):
	- backend: `go test ./...`
	- frontend: `npm ci`, `npm run lint`, `npm run build`
- **Hooks locais** (`frontend/.husky`):
	- `pre-commit`: `lint-staged` (frontend) + testes backend quando `backend/` muda
	- `commit-msg`: valida Conventional Commits

Ativar hooks quando houver `.git`:

```powershell
Set-Location "c:\Users\Danilo Alves de Souz\Projeto-Recrutamento-Selecao"
git config core.hooksPath frontend/.husky
```

## Troubleshooting Rápido

- **Porta 8080 em uso**: backend do compose usa `8081` publicado externamente.
- **Sem Go local**: use os comandos via Docker descritos em `backend/README.md`.
- **Badge CI**: substitua `OWNER/REPO` pela URL real do seu repositório.

## Roadmap

### `v1.1` (Qualidade e Segurança)

- Aumentar cobertura de testes (handlers + fluxos críticos)
- Adicionar rate limit e hardening de headers HTTP
- Padronizar erros de API com `error_code` e rastreabilidade
- Melhorar UX de feedback com toasts e estados vazios detalhados

### `v1.2` (Escalabilidade e Produto)

- Implementar papéis/perfis (`recrutador`, `candidato`, `admin`)
- Adicionar filtros avançados e ordenação de vagas/candidaturas
- Criar trilha de auditoria para mudanças de etapa
- Incluir observabilidade (métricas, logs estruturados, dashboards)