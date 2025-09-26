package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/anilsaini81155/golang-country-search-api/internal/country/cache"
	"github.com/anilsaini81155/golang-country-search-api/internal/country/client"
	"github.com/anilsaini81155/golang-country-search-api/internal/country/service"
	"github.com/anilsaini81155/golang-country-search-api/internal/country/transport"
)

func main() {
	c := cache.NewInMemoryCache()
	cl := client.NewRestCountryClient()
	svc := service.NewCountryService(c, cl)
	handler := transport.NewHTTPHandler(svc)

	srv := &http.Server{
		Addr:    ":8000",
		Handler: handler,
	}

	go func() {
		log.Println("Starting server on :8000")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Could not listen: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server Shutdown Failed:%+v", err)
	}
	log.Println("Server exited")
}
