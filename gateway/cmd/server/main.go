package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	gateway "github.com/Sachin1373/smartcache-gateway"
	"github.com/Sachin1373/smartcache-gateway/internal/cache"
	"github.com/Sachin1373/smartcache-gateway/internal/proxy"
)

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status":"ok"}`))
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", healthHandler)
	cache := cache.NewCache("localhost:6379")
	proxy := proxy.NewProxy("http://localhost:5000")

	gateway := gateway.NewGateway(cache, proxy)
	fmt.Println("Hello")
	mux.HandleFunc("/", gateway.Handle)
	s := &http.Server{
		Addr:         ":8080",
		Handler:      mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	log.Println("Server started at ", s.Addr)
	log.Fatal(s.ListenAndServe())
}
