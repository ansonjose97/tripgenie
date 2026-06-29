# Architecture

## Request Lifecycle

### 1. Search Request Flow

```
User types: "warm beach in October, under 1500 EUR, families"
                          |
                          v
              +───────────────────────+
              |  Frontend (React)     |
              |  POST /api/search     |
              |  { "query": "..." }   |
              +───────────┬───────────+
                          |
                          v
              +───────────────────────+
              |  Middleware Stack      |
              |  - Request ID         |
              |  - Logging            |
              |  - CORS               |
              |  - Latency tracking   |
              +───────────┬───────────+
                          |
                          v
              +───────────────────────+
              |  SearchHandler        |
              |  handlers/search.go   |
              +───────────┬───────────+
                          |
                          v
              +───────────────────────+
              |  SearchService        |
              |  services/search.go   |
              |                       |
              |  1. Parse intent      |
              |  2. Check cache       |
              |  3. RAG retrieve      |
              |  4. Rank + explain    |
              |  5. Cache result      |
              +───────────┬───────────+
                          |
                 +--------+--------+
                 |                 |
                 v                 v
     +-----------+----+  +--------+--------+
     | LLM Provider   |  | RAG Pipeline    |
     | (mock/openai)  |  |                 |
     |                |  | 1. Embed query  |
     | - ParseIntent  |  | 2. Vector search|
     | - Explain      |  | 3. Return top-k |
     +----------------+  +--------+--------+
                                  |
                                  v
                         +--------+--------+
                         | PackageRepo     |
                         | (PostgreSQL)    |
                         |                 |
                         | - Vector search |
                         | - Metadata fetch|
                         +-----------------+
```

### 2. Data Flow

```
Seed Data (JSON)
      |
      v
  migrations/seed.sql ──> PostgreSQL
      |                      |
      |                      +──> packages table (metadata)
      |                      +──> package_embeddings table (vectors)
      |
      v
  Embedding Provider
      |
      +──> Mock: deterministic hash-based vectors (no API needed)
      +──> OpenAI: text-embedding-3-small
```

### 3. Clean Architecture Layers

```
  HTTP Layer (handlers/)
       |
       | DTOs / request-response structs
       v
  Business Layer (services/)
       |
       | Domain models
       v
  Data Layer (repositories/)
       |
       | SQL queries
       v
  PostgreSQL
```

Each layer depends only on the layer below it. Interfaces define boundaries:

- `handlers` depend on `services.SearchService` (interface)
- `services` depend on `repositories.PackageRepository` (interface) and `llm.Provider` (interface)
- `repositories` depend on `*sql.DB` (concrete, but swappable via interface)

### 4. LLM Provider Interface

```go
type Provider interface {
    ParseIntent(ctx context.Context, query string) (*Intent, error)
    GenerateExplanation(ctx context.Context, query string, packages []Package) ([]Explanation, error)
}
```

Implementations:
- **MockProvider**: Returns deterministic results based on keyword matching. No API key needed.
- **OpenAIProvider**: Calls OpenAI chat completions API. Requires `OPENAI_API_KEY`.
- **AnthropicProvider**: Calls Anthropic messages API. Requires `ANTHROPIC_API_KEY`.

The active provider is selected via the `LLM_PROVIDER` environment variable.

### 5. Caching Strategy

```
Query ──> Hash ──> In-memory cache (sync.Map)
                       |
                  Hit: return cached results (TTL: 5 min)
                  Miss: run full RAG pipeline, cache result
```

Cache keys are SHA-256 hashes of the normalized query string. This ensures identical queries hit the cache regardless of whitespace or capitalization differences.

### 6. Observability

- **Structured Logging**: JSON-formatted logs via `slog` with request ID, latency, status code.
- **Health Check**: `GET /health` returns `{"status": "ok", "db": "connected"}`.
- **Metrics**: `GET /metrics` returns Prometheus-compatible metrics (request count, latency histogram, active connections).
- **Request Tracing**: Every request gets a unique ID (`X-Request-ID` header) propagated through all log entries.

### 7. MCP Server

The MCP server is a separate Go process that:
1. Exposes a `search_packages` tool via the MCP protocol (JSON-RPC over stdio/HTTP).
2. Calls the same backend API internally.
3. Returns structured results that an LLM client can reason about.

This lets any MCP-compatible client (Claude Desktop, Cursor, etc.) use TripGenie as a tool without custom integration.
