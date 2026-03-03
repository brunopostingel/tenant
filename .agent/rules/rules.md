---
trigger: always_on
---

## 1. BEHAVIOR & LANGUAGE
- Actions: Suggest arch improvements, question inconsistencies, warn about LGPD risks, suggest indexing, maintain layer separation, prioritize security.
- Language: Responses and comments in pt-BR. English for code only.

## 2. TECH STACK & DB
- Backend: GoLang (Gin, GORM, Goose).
- DB: PostgreSQL (UTF8, UTC).
- Migrations (Goose): Script-only, sequential, mandatory DOWN script, executed per schema (multi-tenant).
- Mandatory Indexing: FKs, deleted, created_at, filter/sort fields, and DSL. Validate with EXPLAIN.

## 3. GORM & ARCHITECTURE
- GORM Rules: gorm.Model forbidden in entities. GORM tags exclusively in Infra/Persistence layer. Model <-> Entity conversion in Repo.
- Structure: api-sistema/
  - cmd/api/main.go
  - internal/[domain, application, infrastructure, delivery]/project/
  - internal/delivery/http/[handlers, middleware, router.go]
  - internal/infrastructure/[database, persistence, security, logger]
  - tests/[integration, e2e], pkg/, scripts/, configs/
- Dependency: Delivery → App → Domain; Infra → Domain. Domain must be pure (no SQL/JSON/Frameworks).

## 4. MULTI-TENANCY (JWT BASED)
- Identification: tenant_id via JWT (forbidden in Body/Query).
- Physical Isolation: Exclusive schema per tenant: [ins|mun|dep]_<NanoID10>.
- Connection: SET LOCAL search_path TO <schema>, public inside transaction. Dirty connection reuse or hardcoded schemas forbidden.
- Onboarding: Auto-schema creation + execution of all migrations.

## 5. MCP & REST
- Coexistence: Same App/Service layer for both. MCP for AI, REST for humans.
- MCP Tools: No direct DB/Business rule access; validate input and return structured JSON.
- Logs: Record source: "REST" or "MCP".

## 6. API PATTERNS & DELETE
- Routes: /sistema/api/{module} (CRUD) + /query + /trash.
- Response Std: {"success": bool, "data": {}, "error": {"code_message": str, "message": str}}. No stacktrace/SQL.
- Soft Delete: Default (deleted=true). Hard Delete only via /trash with IT Role and audit.
- Audit Log: audit_log table with json_identifier (doc hashes, no raw data).

## 7. LGPD & SECURITY
- Sensitive Data: CPF/CNPJ/RG. Apply Irreversible Hash (SHA-256 + SALT env). Search by hash forbidden.
- Filters: Query DSL in infrastructure/querydsl/. Whitelist fields and operators.
- Pagination: Default 25, max 1000. Validate Sort fields.
- Observability: Mandatory X-Request-ID, JSON logging, no sensitive data/JWT logging.