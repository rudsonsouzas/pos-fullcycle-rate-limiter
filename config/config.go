package config

import (
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type TokenConfig struct {
	MaxRequests   int
	BlockDuration time.Duration
}

type Config struct {
	RedisAddr                 string
	IPMaxRequests             int
	IPBlockDuration           time.Duration
	DefaultTokenMaxRequests   int
	DefaultTokenBlockDuration time.Duration
	TokenConfigs              map[string]TokenConfig
}

func LoadConfig() *Config {
	if err := godotenv.Load(); err != nil {
		log.Println("Nenhum arquivo .env encontrado, usando variáveis de ambiente.")
	}

	return &Config{
		RedisAddr:                 getEnv("REDIS_ADDR", "localhost:6379"),
		IPMaxRequests:             getEnvAsInt("IP_MAX_REQUESTS", 5),
		IPBlockDuration:           getEnvAsDuration("IP_BLOCK_DURATION", time.Minute),
		DefaultTokenMaxRequests:   getEnvAsInt("DEFAULT_TOKEN_MAX_REQUESTS", 20),
		DefaultTokenBlockDuration: getEnvAsDuration("DEFAULT_TOKEN_BLOCK_DURATION", time.Minute),
		TokenConfigs:              parseTokenConfigs(getEnv("TOKEN_CONFIG", "")),
	}
}

func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}

func getEnvAsInt(key string, fallback int) int {
	strValue := getEnv(key, "")
	if value, err := strconv.Atoi(strValue); err == nil {
		return value
	}
	return fallback
}

func getEnvAsDuration(key string, fallback time.Duration) time.Duration {
	strValue := getEnv(key, "")
	if value, err := time.ParseDuration(strValue); err == nil {
		return value
	}
	return fallback
}

func parseTokenConfigs(configStr string) map[string]TokenConfig {
	configs := make(map[string]TokenConfig)
	if configStr == "" {
		return configs
	}

	pairs := strings.Split(configStr, ",")
	for _, pair := range pairs {
		parts := strings.Split(strings.TrimSpace(pair), ":")
		if len(parts) != 3 {
			log.Printf("Configuração de token inválida, pulando: %s", pair)
			continue
		}

		token := parts[0]
		maxRequests, err1 := strconv.Atoi(parts[1])
		blockDuration, err2 := time.ParseDuration(parts[2])

		if err1 != nil || err2 != nil {
			log.Printf("Erro ao analisar a configuração para o token '%s', pulando: %s", token, pair)
			continue
		}

		configs[token] = TokenConfig{
			MaxRequests:   maxRequests,
			BlockDuration: blockDuration,
		}
	}
	return configs
}
