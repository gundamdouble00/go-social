package main

import (
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/gundamdouble00/social/cmd/api"
	"github.com/gundamdouble00/social/cmd/config"
)

func main() {
	cfg, err := config.LoadEnv()
	if err != nil {
		log.Fatal(err)
	}

	srv := &http.Server{
		Handler:      api.NewServer(cfg).Routes(),
		Addr:         ":" + cfg.Port,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  time.Minute,
	}
	log.Printf("Serving on port: %s", cfg.Port)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("Couldn't start server: %v", err)
	}
}
