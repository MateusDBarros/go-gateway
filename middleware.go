package main

import (
	"crypto/rand"
	"fmt"
	"log"
	"math/big"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var (
	visitors = make(map[string][]time.Time)
	mu       sync.Mutex

	limit      = 5               // Max requests
	windowTime = time.Minute * 1 // Per this timeframe
)

type responseRecorder struct {
	http.ResponseWriter
	StatusCode int
}

func (rec *responseRecorder) WriteHeader(code int) {
	rec.StatusCode = code
	rec.ResponseWriter.WriteHeader(code)
}

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		writer := &responseRecorder{ResponseWriter: w, StatusCode: http.StatusOK}
		reqID := r.Header.Get("X-Request-Id")
		next.ServeHTTP(writer, r)
		elapsed := time.Since(start)

		log.Printf("[%s] %q %v %v %v", r.Method, r.URL.Path, writer.StatusCode, reqID, elapsed)

	})
}

func requestIDMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		uniqueId, err := rand.Int(rand.Reader, big.NewInt(10000))
		if err != nil {
			log.Fatal(err)
		}

		r.Header.Set("X-Request-Id", uniqueId.String())
		w.Header().Set("X-Request-ID", uniqueId.String())
		next.ServeHTTP(w, r)

	})
}

func authMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		auth := r.Header.Get("Authorization")

		if auth == "" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		token := strings.TrimPrefix(auth, "Bearer ")
		parsed, err := jwt.Parse(token, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
			}
			return jwtKey, nil
		})
		if err != nil || !parsed.Valid {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func rateLimitMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		ipAddress := strings.Split(r.RemoteAddr, ":")[0]
		if !isAllowed(ipAddress) {
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		next.ServeHTTP(w, r)

	})
}

type Middleware func(http.Handler) http.Handler

func chain(h http.Handler, middlewares ...Middleware) http.Handler {
	for i := len(middlewares) - 1; i >= 0; i-- {
		h = middlewares[i](h)
	}

	return h
}
