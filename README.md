# TripGenie - AI-Powered Package Holiday Recommendation Platform

An intelligent travel recommendation system that parses natural-language trip descriptions, retrieves matching holiday packages via RAG (Retrieval-Augmented Generation), and presents ranked results with AI-generated explanations.

![TripGenie Screenshot](screenshots/Screenshot%202026-06-29%20141546.png)

The user types a natural-language query (e.g. "warm beach in October, under 1500 EUR, direct flight from Stuttgart, good for families"). TripGenie parses the intent, retrieves matching packages via RAG, and displays ranked results as cards -- each with price, hotel rating, duration, meal plan, and an AI-generated "Why this fits" explanation.

## Architecture Overview

```
                                 +------------------+
                                 |   React + TS UI  |
                                 |  (Vite, :5173)   |
                                 +--------+---------+
                                          |
                                     HTTP/REST
                                          |
                                 +--------v---------+
                                 |   Go REST API    |
                                 |   (:8080)        |
                                 |                  |
                                 | +──────────────+ |
                                 | | Intent Parse | |
                                 | |   (LLM)     | |
                                 | +──────┬───────+ |
                                 |        |         |
                                 | +──────v───────+ |
                                 | | RAG Pipeline | |
                                 | | embed+search | |
                                 | +──────┬───────+ |
                                 |        |         |
                                 | +──────v───────+ |
                                 | | Rank + Explain| |
                                 | |   (LLM)      | |
                                 | +──────────────+ |
                                 +--------+---------+
                                          |
                                    +-----+-----+
                                    |           |
                             +------v--+  +-----v------+
                             |PostgreSQL|  | MCP Server |
                             | (:5432)  |  |  (:9090)   |
                             +----------+  +------------+
```

## How It Works

1. **User Input**: User describes their ideal trip in natural language (e.g., "warm beach in October, under 1500 EUR, direct flight from Stuttgart, good for families").
2. **Intent Parsing**: The LLM extracts structured intent -- destination preferences, budget, dates, travel constraints, traveler type.
3. **RAG Retrieval**: The query is embedded into a vector, and the top-k most similar holiday packages are retrieved from the vector store.
4. **Ranking & Explanation**: The LLM ranks retrieved packages by relevance and generates natural-language explanations of why each package fits.
5. **Comparison View**: The frontend displays results in a comparison table with explanations, filters, and sorting.

## RAG Pipeline

The Retrieval-Augmented Generation pipeline grounds LLM responses in real package data:

1. **Seeding**: 200 realistic holiday packages are loaded into PostgreSQL and embedded at startup.
2. **Embedding**: Each package is converted to a text representation (destination, price, amenities, description) and embedded using a configurable embedding provider. The mock provider uses TF-IDF-style hashing for deterministic local operation.
3. **Vector Storage**: Embeddings are stored in PostgreSQL using the `pgvector` extension (or an in-memory fallback for the mock provider).
4. **Retrieval**: The user query is embedded with the same model, and cosine similarity finds the top-k (default 10) matching packages.
5. **Grounding**: Retrieved packages are injected into the LLM prompt as context, ensuring responses reference real data.

## MCP Integration

[Model Context Protocol (MCP)](https://modelcontextprotocol.io/) is an open standard that lets LLM clients discover and call external tools. TripGenie exposes its search as an MCP tool so that any MCP-compatible client (Claude Desktop, Cursor, etc.) can search holiday packages programmatically.

- The MCP server runs on port 9090 and exposes a `search_packages` tool.
- See `mcp-server/README.md` for protocol details and usage.
- **Why MCP?** It decouples the search capability from any single UI. An LLM agent can autonomously search, compare, and book packages without custom integration code.

## Design Decisions & Trade-offs

| Decision | Rationale | Trade-off |
|---|---|---|
| **Go for backend** | Fast compile times, strong concurrency, small binaries, excellent for REST APIs | Smaller ecosystem for ML/AI compared to Python |
| **LLM provider abstraction** | Swap between mock/OpenAI/Anthropic/Ollama without code changes | Slight over-engineering for a single-provider use case |
| **Mock LLM as default** | Runs without API keys; deterministic for testing | Responses are less natural than a real LLM |
| **Ollama for local AI** | Free, runs locally via Ollama -- no API keys, no cost. Robust JSON sanitization handles messy small-model output (comment stripping, flexible type parsing, fallback explanations) | Slower on low-RAM machines; response quality depends on model size |
| **pgvector for embeddings** | Native PostgreSQL extension, no separate vector DB | Scaling limits vs. dedicated vector DBs (Pinecone, Weaviate) |
| **Monorepo** | Single repo for all components, atomic commits, shared CI | Can grow unwieldy for large teams |
| **RAG over fine-tuning** | No training needed, data updates instantly, transparent retrieval | Retrieval quality depends on embedding model |
| **MCP server as separate process** | Clean separation of concerns, independently deployable | Extra container to manage |

## What I Would Change at Scale

- **Vector DB**: Replace pgvector with a dedicated vector database (Weaviate, Qdrant) for billion-scale embeddings.
- **Streaming**: Use Server-Sent Events or WebSockets for streaming LLM responses to the UI.
- **Caching**: Add Redis for caching frequent queries and embedding results. Currently uses in-memory cache.
- **Auth**: Add JWT-based authentication and user sessions for personalized recommendations.
- **Search**: Hybrid search combining vector similarity with traditional filters (price range, date, destination).
- **Booking**: Integrate with real booking APIs (Amadeus, Sabre) instead of static seed data.
- **Observability**: Add distributed tracing (OpenTelemetry), dashboards (Grafana), and alerting.
- **Rate limiting**: Add per-user rate limiting on LLM calls to control costs.
- **Horizontal scaling**: Stateless API behind a load balancer; read replicas for PostgreSQL.

## Running Locally

### Prerequisites
- Docker and Docker Compose

### Quick Start (one command)

**With mock LLM (no AI, keyword matching only -- no setup needed):**
```bash
docker compose up --build
```

**With Ollama (free local AI -- requires [Ollama](https://ollama.com) installed):**
```bash
# First, install Ollama and pull a model:
ollama pull phi3:mini        # 2.2 GB, good for 8 GB RAM
# or
ollama pull mistral          # 4.4 GB, better quality, needs 16 GB+ RAM

# Then start TripGenie with Ollama:
LLM_PROVIDER=ollama OLLAMA_MODEL=phi3:mini docker compose up --build
```

**With OpenAI or Anthropic (paid API):**
```bash
LLM_PROVIDER=openai OPENAI_API_KEY=sk-... docker compose up --build
```

This starts:
- **Frontend**: http://localhost:5173
- **Backend API**: http://localhost:8080
- **MCP Server**: http://localhost:9090
- **PostgreSQL**: localhost:5432

> **Note:** When using Ollama, responses may take 10-50 seconds on machines with 8 GB RAM since the model runs on CPU. The UI will show a loading spinner while the model thinks.

### Running Without Docker

**Backend:**
```bash
cd backend
go mod download
# Set environment variables (see backend/.env.example)
go run ./cmd/api
```

**Frontend:**
```bash
cd frontend
npm install
npm run dev
```

### Environment Variables

| Variable | Default | Description |
|---|---|---|
| `LLM_PROVIDER` | `mock` | LLM provider: `mock`, `openai`, `anthropic`, `ollama` |
| `OPENAI_API_KEY` | - | Required if `LLM_PROVIDER=openai` |
| `ANTHROPIC_API_KEY` | - | Required if `LLM_PROVIDER=anthropic` |
| `OLLAMA_URL` | `http://host.docker.internal:11434` | Ollama server URL (auto-resolves to host machine from Docker) |
| `OLLAMA_MODEL` | `llama3.2` | Ollama model name (e.g., `phi3:mini`, `mistral`, `llama3.2`) |
| `DATABASE_URL` | `postgres://tripgenie:tripgenie@localhost:5432/tripgenie?sslmode=disable` | PostgreSQL connection string |
| `PORT` | `8080` | Backend API port |
| `MCP_PORT` | `9090` | MCP server port |
| `LOG_LEVEL` | `info` | Log level: `debug`, `info`, `warn`, `error` |

### Running Tests

```bash
# Backend
cd backend && go test ./...

# Frontend
cd frontend && npm test

# Lint
cd backend && golangci-lint run
cd frontend && npm run lint
```

## Project Structure

```
tripgenie/
  backend/
    cmd/api/             # Application entrypoint
    internal/
      handlers/          # HTTP handlers (controllers)
      services/          # Business logic
      repositories/      # Data access layer
      models/            # Domain models
      middleware/         # HTTP middleware (logging, CORS, metrics)
      config/            # Configuration loading
      llm/               # LLM provider abstraction (mock, openai, ollama)
      rag/               # RAG pipeline (embed, retrieve, rank)
      embeddings/        # Embedding provider abstraction
    migrations/          # SQL migrations
    testdata/            # Test fixtures
  frontend/
    src/
      components/        # React components
      hooks/             # Custom React hooks
      types/             # TypeScript type definitions
      services/          # API client
      mocks/             # MSW mock handlers
      assets/            # Static assets
  mcp-server/            # MCP server (Go)
  docs/                  # Architecture documentation
  .github/workflows/     # CI/CD pipelines
  docker-compose.yml     # Full stack orchestration
```

## License

MIT
