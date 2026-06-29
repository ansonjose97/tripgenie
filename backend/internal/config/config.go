package config

import "os"

type Config struct {
	Port           string
	DatabaseURL    string
	LLMProvider    string
	OpenAIKey      string
	AnthropicKey   string
	OllamaURL      string
	OllamaModel    string
	MCPPort        string
	LogLevel       string
	AllowedOrigins string
}

func Load() *Config {
	return &Config{
		Port:           getEnv("PORT", "8080"),
		DatabaseURL:    getEnv("DATABASE_URL", "postgres://tripgenie:tripgenie@localhost:5432/tripgenie?sslmode=disable"),
		LLMProvider:    getEnv("LLM_PROVIDER", "mock"),
		OpenAIKey:      getEnv("OPENAI_API_KEY", ""),
		AnthropicKey:   getEnv("ANTHROPIC_API_KEY", ""),
		OllamaURL:      getEnv("OLLAMA_URL", "http://localhost:11434"),
		OllamaModel:    getEnv("OLLAMA_MODEL", "llama3.2"),
		MCPPort:        getEnv("MCP_PORT", "9090"),
		LogLevel:       getEnv("LOG_LEVEL", "info"),
		AllowedOrigins: getEnv("ALLOWED_ORIGINS", "http://localhost:5173"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
