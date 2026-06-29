# TripGenie MCP Server

## What is MCP?

**Model Context Protocol (MCP)** is an open standard by Anthropic that lets LLM clients discover and call external tools through a unified interface. Think of it as "USB for AI tools" -- any MCP-compatible client can plug into any MCP server without custom integration code.

## How TripGenie Uses MCP

This MCP server wraps TripGenie's holiday package search as an MCP tool. Any MCP client can:

1. **Discover** the `search_packages` tool via `GET /mcp/tools`
2. **Execute** searches via `POST /mcp/execute`

## Endpoints

### `GET /mcp/tools` - Tool Discovery

Returns available tools and their input schemas.

```json
{
  "tools": [
    {
      "name": "search_packages",
      "description": "Search for holiday packages using natural language...",
      "inputSchema": {
        "type": "object",
        "properties": {
          "query": {
            "type": "string",
            "description": "Natural language trip description"
          }
        },
        "required": ["query"]
      }
    }
  ]
}
```

### `POST /mcp/execute` - Tool Execution

```json
{
  "tool": "search_packages",
  "input": {
    "query": "warm beach in October, under 1500 EUR, direct flight from Stuttgart"
  }
}
```

Returns the same response as the backend `/api/search` endpoint.

### `GET /health` - Health Check

```json
{"status": "ok", "service": "mcp-server"}
```

## Why MCP?

- **Interoperability**: Claude Desktop, Cursor, or any custom agent can search packages without knowing TripGenie's API.
- **Composability**: An agent can combine TripGenie with other MCP tools (calendar, booking, payments).
- **Discoverability**: Clients auto-discover available tools and their schemas.
- **Separation of concerns**: The MCP server is independently deployable and testable.

## Running

```bash
# Standalone
MCP_PORT=9090 API_BASE_URL=http://localhost:8080 go run .

# Via Docker Compose (starts automatically)
docker compose up
```
