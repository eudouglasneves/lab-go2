package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/douglasneves/lab2-cep-weather-otel/internal/service-a"
	"github.com/douglasneves/lab2-cep-weather-otel/internal/tracing"
)

func main() {
	// Configuration
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	serviceBURL := os.Getenv("SERVICE_B_URL")
	if serviceBURL == "" {
		serviceBURL = "http://localhost:8081"
	}

	otelEndpoint := os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT")
	if otelEndpoint == "" {
		otelEndpoint = "localhost:4317"
	}

	serviceName := os.Getenv("OTEL_SERVICE_NAME")
	if serviceName == "" {
		serviceName = "service-a"
	}

	// Initialize OpenTelemetry
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	log.Printf("Initializing Tracer for %s connecting to %s", serviceName, otelEndpoint)
	_, cleanup, err := tracing.InitTracer(ctx, serviceName, otelEndpoint)
	if err != nil {
		log.Printf("Warning: Failed to initialize OpenTelemetry tracer: %v. Tracing will be disabled.", err)
	} else {
		defer func() {
			shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer shutdownCancel()
			if err := cleanup(shutdownCtx); err != nil {
				log.Printf("Error shutting down tracer: %v", err)
			}
		}()
	}

	// Initialize Handler
	h := service_a.NewHandler(serviceBURL)

	// Create ServeMux
	mux := http.NewServeMux()

	// Register POST endpoint with HTTP tracing middleware
	mux.Handle("POST /", tracing.HTTPMiddleware(serviceName, http.HandlerFunc(h.HandleWeather)))

	// Health check endpoint (not traced)
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("OK"))
	})

	log.Printf("Service A starting on port %s...", port)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatalf("Service A failed to start: %v", err)
	}
}
