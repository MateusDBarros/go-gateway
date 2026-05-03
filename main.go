package main

import (
	"gogateway/backend"
	"log"
	"net/http"
)

var (
	jwtKey       = []byte("secret-key") // this should come as in a env file
	loadBalancer *backend.ServerPool
)

func main() {

	loadBalancer = backend.NewServerPool()

	servers := []string{
		"localhost:9001",
		"localhost:9002",
		"localhost:9003",
	}

	for _, server := range servers {

		b := backend.NewBackend(server)
		b.CheckStatus()
		loadBalancer.AddBackend(b)
	}
	go loadBalancer.HealthCheck()

	mux := http.NewServeMux()

	mux.Handle("GET /api", chain(
		http.HandlerFunc(handleAPI),
		requestIDMiddleware,
		loggingMiddleware,
		rateLimitMiddleware,
		authMiddleware,
	))

	mux.Handle("GET /health", chain(
		http.HandlerFunc(handleHealth),
		requestIDMiddleware,
		loggingMiddleware))

	mux.Handle("POST /login", chain(
		http.HandlerFunc(handleLogin),
		requestIDMiddleware,
		loggingMiddleware,
		rateLimitMiddleware,
	))

	server := http.Server{
		Addr:    ":8080",
		Handler: mux,
	}
	err := http.ListenAndServe(server.Addr, server.Handler)
	if err != nil {
		log.Fatal(err)
		return
	}

}
