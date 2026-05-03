package main

import (
	"encoding/json"
	"net/http"
	"net/http/httputil"
	"net/url"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func handleHealth(w http.ResponseWriter, r *http.Request) {
	response := map[string]string{"status": "ok"}

	w.Header().Set("Content-Type", "application/json")
	err := json.NewEncoder(w).Encode(response)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func handleLogin(w http.ResponseWriter, r *http.Request) {

	claims := jwt.MapClaims{}
	exp := time.Now().Add(time.Minute * 5).Unix()
	claims["exp"] = exp
	claims["user"] = "admin"

	newToken := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	token, err := newToken.SignedString(jwtKey)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	response := map[string]string{"token": token}

	w.Header().Set("Content-Type", "application/json")
	err = json.NewEncoder(w).Encode(response)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func handleAPI(w http.ResponseWriter, r *http.Request) {
	targetUrl, err := loadBalancer.GetNextPeer()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	parsedUrl, err := url.Parse(targetUrl)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	proxy := httputil.ReverseProxy{
		Rewrite: func(request *httputil.ProxyRequest) {
			request.SetURL(parsedUrl)
			request.Out.Host = parsedUrl.Host
		},
	}
	proxy.ServeHTTP(w, r)
}

func isAllowed(ip string) bool {

	mu.Lock()
	defer mu.Unlock()

	timeNow := time.Now()
	filteredTime := make([]time.Time, 0)

	for _, t := range visitors[ip] {
		if timeNow.Sub(t) < windowTime {
			filteredTime = append(filteredTime, t)
		}
	}
	visitors[ip] = filteredTime
	if len(filteredTime) >= limit {
		return false
	}
	visitors[ip] = append(visitors[ip], timeNow)
	return true

}
