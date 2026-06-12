package service_a

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"time"

	"github.com/douglasneves/lab2-cep-weather-otel/internal/tracing"
)

var cepRegex = regexp.MustCompile(`^\d{8}$`)

type Handler struct {
	ServiceBURL string
	HTTPClient  *http.Client
}

func NewHandler(serviceBURL string) *Handler {
	return &Handler{
		ServiceBURL: serviceBURL,
		HTTPClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (h *Handler) HandleWeather(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var payload struct {
		CEP interface{} `json:"cep"`
	}

	// Read body safely
	bodyBytes, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "invalid zipcode", http.StatusUnprocessableEntity)
		return
	}

	if err := json.Unmarshal(bodyBytes, &payload); err != nil {
		http.Error(w, "invalid zipcode", http.StatusUnprocessableEntity)
		return
	}

	cepStr, ok := payload.CEP.(string)
	if !ok {
		http.Error(w, "invalid zipcode", http.StatusUnprocessableEntity)
		return
	}

	if !cepRegex.MatchString(cepStr) {
		http.Error(w, "invalid zipcode", http.StatusUnprocessableEntity)
		return
	}

	// Construct request to Service B
	targetURL := fmt.Sprintf("%s/weather/%s", h.ServiceBURL, cepStr)
	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, targetURL, nil)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to create request: %v", err), http.StatusInternalServerError)
		return
	}

	// Inject tracing context from current request to target request headers
	tracing.InjectSpan(r.Context(), req)

	// Send request to Service B
	resp, err := h.HTTPClient.Do(req)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to contact Service B: %v", err), http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	// Forward response headers (like Content-Type)
	w.Header().Set("Content-Type", resp.Header.Get("Content-Type"))
	w.WriteHeader(resp.StatusCode)
	_, _ = io.Copy(w, resp.Body)
}
