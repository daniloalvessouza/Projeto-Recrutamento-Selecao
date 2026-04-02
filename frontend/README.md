# Frontend - Recrutamento & Seleção

SPA em React + TypeScript + Vite para gestão de vagas e candidaturas.

## Sumário

- [Visão Geral](#visão-geral)
- [Stack](#stack)
- [Variáveis de Ambiente](#variáveis-de-ambiente)
- [Execução Local](#execução-local)
- [Scripts](#scripts)
- [Autenticação](#autenticação)
- [Funcionalidades Entregues](#funcionalidades-entregues)
- [Arquitetura (Fluxo)](#arquitetura-fluxo)
- [Sequência de Sessão (Login)](#sequência-de-sessão-login)
- [Fluxo de Dados](#fluxo-de-dados)
- [Qualidade e Padronização](#qualidade-e-padronização)

## Visão Geral

- **Módulo**: aplicação cliente (SPA)
- **Responsabilidade**: experiência do usuário, roteamento e integração com API
- **Documentação relacionada**: `../README.md` e `../backend/README.md`

## Stack

- React 18
- TypeScript
- Vite
- Axios
- React Router
- ESLint

## Variáveis de Ambiente

Copie `frontend/.env.example` para `frontend/.env`.

| Variável | Descrição | Padrão |
|---|---|---|
| `VITE_API_URL` | URL base da API | `http://localhost:8080/api` |

Em Docker Compose atual, use `http://localhost:8081/api`.

## Execução Local

```powershell
Set-Location "c:\Users\Danilo Alves de Souz\Projeto-Recrutamento-Selecao\frontend"
npm install
npm run dev
```

App em `http://localhost:5173`.

## Scripts

```powershell
Set-Location "c:\Users\Danilo Alves de Souz\Projeto-Recrutamento-Selecao\frontend"
npm run test
npm run test:watch
npm run test:coverage
npm run lint
npm run build
npm run preview
```

## Testes

- Testes unitários usam `Vitest` + `React Testing Library`
- Testes de API end-to-end usam `Cypress`

Execução rápida:

```powershell
Set-Location "c:\Users\Danilo Alves de Souz\Projeto-Recrutamento-Selecao\frontend"
npm run test
npm run test:coverage
npm run cypress:api
```

## Autenticação

- Sessão baseada em cookie `httpOnly` (backend define cookie)
- `withCredentials` habilitado no cliente Axios
- Rotas públicas bloqueadas para usuário logado (`/login` e `/register`)
- Refresh da página mantém sessão quando cookie está válido

## Funcionalidades Entregues

- Cadastro e login
- Busca de vagas com paginação
- Cadastro de vaga
- Candidatura em vaga
- Minhas vagas
- Minhas candidaturas
- Gestão de etapas de candidatos por vaga (`aplicado`, `triagem`, `entrevista`, `teste`, `oferta`, `aprovado`, `reprovado`)

## Arquitetura (Fluxo)

```mermaid
flowchart TD
	A[Browser] --> B[React App]
	B --> C[AuthContext]
	B --> D[Rotas Protegidas]
	D --> E[Login / Register]
	D --> F[Dashboard]
	F --> G[Busca de Vagas + Paginação]
	F --> H[Minhas Vagas]
	F --> I[Minhas Candidaturas]
	F --> J[Gestão de Etapas]
	C --> K[Axios API Client withCredentials]
	K --> L[Backend /api]
```

## Sequência de Sessão (Login)

```mermaid
sequenceDiagram
	participant U as Usuário
	participant R as React App
	participant C as AuthContext
	participant A as Axios Client
	participant B as Backend

	U->>R: Acessa /login
	U->>R: Envia email/senha
	R->>C: login(credentials)
	C->>A: POST /api/auth/login
	A->>B: withCredentials
	B-->>A: 200 + Set-Cookie httpOnly
	A-->>C: user autenticado
	C-->>R: estado isAuthenticated=true
	U->>R: Atualiza a página
	R->>C: restoreSession()
	C->>A: GET /api/auth/me
	A->>B: envia cookie automaticamente
	B-->>A: user autenticado
	A-->>C: sessão restaurada
```

## Fluxo de Dados

- `components/pages` consomem estado e ações do `AuthContext`
- Cliente HTTP centralizado em `src/lib/api.ts` (`withCredentials`)
- Dados de API trafegam como DTOs tipados em `src/types.ts`
- Rotas protegidas usam `ProtectedRoute` e públicas usam `PublicOnlyRoute`
- Dashboard coordena leitura/escrita de vagas, candidaturas e etapas

## Qualidade e Padronização

O frontend possui:

- `eslint` via `npm run lint`
- hooks com `Husky + lint-staged + commitlint` em `frontend/.husky`

Ativação dos hooks (quando houver `.git` no projeto):

```powershell
Set-Location "c:\Users\Danilo Alves de Souz\Projeto-Recrutamento-Selecao"
git config core.hooksPath frontend/.husky
```