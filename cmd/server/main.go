package main

import (
	"fmt"
	"log"
	"net/http"

	"rate-limiter/config"
	"rate-limiter/internal/limiter"
	"rate-limiter/internal/middleware"
	"rate-limiter/internal/storage"
)

func main() {
	cfg := config.LoadConfig()
	log.Println("Configurações carregadas com sucesso.")

	redisStore, err := storage.NewRedisStorage(cfg.RedisAddr)
	if err != nil {
		log.Fatalf("Falha ao conectar com o Redis: %v", err)
	}
	log.Println("Conexão com o Redis estabelecida.")

	rateLimiter := limiter.NewRateLimiter(redisStore)

	rateLimiterMiddleware := middleware.NewMiddleware(rateLimiter, cfg)

	mux := http.NewServeMux()

	helloHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		fmt.Fprintln(w, "Hello! Your request was successful.")
	})

	mux.Handle("/", rateLimiterMiddleware.Handler(helloHandler))

	port := "8080"
	log.Printf("Servidor iniciado na porta %s", port)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatalf("Falha ao iniciar o servidor: %v", err)
	}
}
