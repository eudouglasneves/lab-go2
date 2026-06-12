package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/douglasneves/lab2-cep-weather-otel/internal/service-b"
	"github.com/douglasneves/lab2-cep-weather-otel/internal/tracing"
)

func main() {
	// Configuration
	port := os.Getenv("PORT")
	if port == "" {
		port = "8081"
	}

	weatherAPIKey := os.Getenv("WEATHER_API_KEY")
	if weatherAPIKey == "" {
		log.Println("Warning: WEATHER_API_KEY environment variable is not set. Service B will run in mock mode.")
	}

	otelEndpoint := os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT")
	if otelEndpoint == "" {
		otelEndpoint = "localhost:4317"
	}

	serviceName := os.Getenv("OTEL_SERVICE_NAME")
	if serviceName == "" {
		serviceName = "service-b"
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
	h := service_b.NewHandler(weatherAPIKey)

	// Create ServeMux
	mux := http.NewServeMux()

	// Register GET endpoints with HTTP tracing middleware
	mux.Handle("GET /weather/{cep}", tracing.HTTPMiddleware(serviceName, http.HandlerFunc(h.HandleWeather)))
	mux.Handle("GET /weather", tracing.HTTPMiddleware(serviceName, http.HandlerFunc(h.HandleWeather)))

	// Health check endpoint (not traced)
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("OK"))
	})

	log.Printf("Service B starting on port %s...", port)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatalf("Service B failed to start: %v", err)
	}
}
