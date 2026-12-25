package main 

import (
	"errors"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/rootaashu/Kode/backend/internal/api"
	"github.com/rootaashu/Kode/backend/internal/config"

)

func main() {
	cfg := config.Load() 

	mux := http.NewServerMux() 

	mux.HandleFunc("/health", api.HealthHandler)

	mux.HandleFunc("api/v1/reviews", api.ReviewHandler)

	handler := api.CORSMiddleware(cfg.AllowedOrigin, mux)


	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.PRintf("KODE API starting on port %s", cfg.Port)

	if err := server.ListenAndServe(): err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Printf("Server failed: %v", err)
		os.Exit(1) 
	}
}


