# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

**O-OS (Ontology Operating System)** - A data integration platform that collects metadata from heterogeneous data sources (RDB, NoSQL, APIs), maps them to ontology-based business objects.

## Development Commands

### Backend (Go - Recommended)
```bash
cd backend-go
make run-dev              # Run development server (port 8000)
make dev                  # Run with hot reload (requires air)
make build                # Build binary
make test                 # Run tests
make tidy                 # Tidy dependencies
go mod download           # Download dependencies
```

### Frontend (Next.js)
```bash
cd frontend
npm run dev      # Run development server (port 3000)
npm run build    # Production build
npm run lint     # Run ESLint
```

### Database
PostgreSQL metadata store runs on port 5433 with database `oos_metadata`.

## Architecture

```
┌─────────────────────────────────────────────────────────────┐
│  Frontend (Next.js + React 19 + TanStack Query)            │
│  - UI Components: src/components/                           │
│  - Pages: src/app/ (App Router)                            │
└─────────────────────────────────────────────────────────────┘
                            │
┌─────────────────────────────────────────────────────────────┐
│  Backend API (Go/Gin)                                      │
│  Go: backend-go/                                           │
└─────────────────────────────────────────────────────────────┘
                            │
┌─────────────────────────────────────────────────────────────┐
│  Storage Layer                                              │
│  - Metadata: PostgreSQL (connection info, schemas, etc.)   │
└─────────────────────────────────────────────────────────────┘
```

## Go Backend Structure (backend-go/)

- `cmd/server/main.go` - Entry point with Gin router setup
- `internal/config/` - Configuration (loads from .env)
- `internal/database/` - GORM database connection and migrations
- `internal/models/` - GORM models and DTOs
- `internal/handlers/` - HTTP handlers (controllers)
- `internal/services/` - Business logic (encryption, crawler)

Key patterns:
- Uses Gin web framework with GORM ORM
- Auto-migration on startup
- Passwords encrypted using AES-GCM (PBKDF2-derived key)
- API routes follow `/api/{resource}` convention

### API Endpoints (Go Backend)
- `GET/POST /api/sources` - Source connections CRUD
- `POST /api/sources/:id/test` - Test connection
- `POST /api/sources/:id/crawl` - Crawl schema metadata
- `GET /api/sources/:id/tables` - List tables for a connection
- `GET/POST /api/ontology/types` - Ontology types CRUD
- `GET/POST /api/ontology/properties` - Ontology properties CRUD
- `GET/POST /api/mappings` - Mapping rules CRUD

## Frontend Structure

- `frontend/src/app/` - Next.js App Router pages
  - `/sources` - 데이터 소스 연결 관리
  - `/ontology` - 온톨로지 타입/속성 정의
  - `/mapping` - 소스-온톨로지 매핑 에디터
- `frontend/src/components/` - React components
  - `ui/` - Reusable UI primitives (Button, Input, Modal, etc.)
  - `sources/` - Source connection management components
  - `schema/` - Schema browser components
  - `ontology/` - Ontology type/property management
  - `mapping/` - React Flow based mapping editor
  - `layout/` - Header, Sidebar
- `frontend/src/hooks/` - React Query hooks
  - `useSourceConnections.ts` - Source CRUD + connection test
  - `useSourceTables.ts` - Schema metadata queries
  - `useOntology.ts` - Ontology types/properties CRUD
  - `useMapping.ts` - Mapping rules CRUD
- `frontend/src/types/` - TypeScript interfaces
  - `source.ts`, `ontology.ts`, `mapping.ts`
- Uses `@/*` path alias for `./src/*`
- Tailwind CSS v4 for styling
- TanStack Query for server state management
- @xyflow/react for visual mapping editor

## Key Domain Concepts

- **SourceConnection** - External database connection configuration (Oracle, MySQL, PostgreSQL, MongoDB, REST API)
- **SourceTable/SourceColumn** - Crawled schema metadata from source databases
- **Ontology Type** - Business object definition (e.g., Aircraft, Factory)
- **Ontology Property** - Attributes of object types with data types
- **Mapping Rule** - Links source columns to ontology properties with optional transform expressions

## Development Notes

See `backend-go/DEVLOG.md` for:
- Detailed development history and decisions
- Common issues and solutions (GORM, SQLite compatibility, etc.)
- Checklists for model definitions and testing

## Common Pitfalls to Avoid

1. **GORM field/method name conflict**: Don't name a field `TableName` - it conflicts with the GORM method
2. **DB-specific defaults**: Avoid `default:uuid_generate_v4()` - generate UUIDs in code instead
3. **Column naming**: If JSON field name differs from Go field name, add explicit `gorm:"column:xxx"` tag
4. **JSONB compatibility**: Custom `Scan()` must handle both `[]byte` (PostgreSQL) and `string` (SQLite)

## Documentation

- `docs/plan.md` - Phase 1 설계 문서
- `docs/PRD_DataCollector.md` - 상세 PRD 및 요구사항
- `docs/frontend_architecture.md` - 프론트엔드 아키텍처 가이드
- `docs/api_reference.md` - API 엔드포인트 레퍼런스
- `docs/development_tips.md` - 개발 팁 및 흔한 실수 모음
- `docs/test_guide.md` - 테스트 환경 설정 가이드
- `docs/dev_notes/` - 개발 세션 로그

## Current Implementation Status (Phase 1)

### Completed
- [x] DS-01: Source Connection Form (Modal)
- [x] DS-02: Connection Test Button & Feedback
- [x] DS-03: Source List Page
- [x] CR-01: Schema Collection (PostgreSQL, MySQL)
- [x] ONT-01: Object Type Definition UI
- [x] ONT-02: Property Definition UI
- [x] MAP-01: Visual Mapping (React Flow)

### Remaining
- [ ] MAP-02: Transform Expression support
- [ ] JOB-01: Manual Sync execution
- [ ] JOB-03: Monitoring dashboard

## Test Environment

### Quick Start
```bash
# 1. Start Docker containers
docker-compose up -d

# 2. Start backend (new terminal)
cd backend-go && make run-dev

# 3. Start frontend (new terminal)
cd frontend && npm run dev

# 4. Setup test data
./scripts/setup_test_env.sh --data
```

### Test Databases

| Database | Container | Port | Credentials |
|----------|-----------|------|-------------|
| Metadata PostgreSQL | oos_postgres | 5433 | oos_admin / oos_secret_2024 |
| Test MySQL (Aircraft) | oos_mysql_test | 3307 | root / mysql_root_2024 |
| Test PostgreSQL (Factory) | oos_postgres_test | 5434 | test_user / test_pass_2024 |

Init scripts: `testdata/mysql_init.sql`, `testdata/postgres_init.sql`

### Test Setup Script

```bash
./scripts/setup_test_env.sh          # Full setup (Docker + data)
./scripts/setup_test_env.sh --data   # Data only (if Docker is running)
./scripts/setup_test_env.sh --clean  # Remove all test data
./scripts/setup_test_env.sh --reset  # Clean and recreate
```

See `docs/test_guide.md` for detailed instructions.

항상 docker-compose 명령어 대신 docker compose 명령어를 사용하세요.
