package service_b

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"go.opentelemetry.io/otel"
)

var (
	ErrInvalidZipcode  = errors.New("invalid zipcode")
	ErrZipcodeNotFound = errors.New("can not find zipcode")
)

var cepRegex = regexp.MustCompile(`^\d{8}$`)

type Handler struct {
	ViaCEPBaseURL     string
	WeatherAPIBaseURL string
	WeatherAPIKey     string
	HTTPClient        *http.Client
}

type WeatherResponse struct {
	City  string  `json:"city"`
	TempC float64 `json:"temp_C"`
	TempF float64 `json:"temp_F"`
	TempK float64 `json:"temp_K"`
}

type ViaCEPResponse struct {
	Cep        string      `json:"cep"`
	Localidade string      `json:"localidade"`
	Erro       interface{} `json:"erro"`
}

type WeatherAPIResponse struct {
	Current struct {
		TempC float64 `json:"temp_c"`
	} `json:"current"`
	Error *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

func NewHandler(weatherAPIKey string) *Handler {
	return &Handler{
		ViaCEPBaseURL:     "https://viacep.com.br",
		WeatherAPIBaseURL: "https://api.weatherapi.com",
		WeatherAPIKey:     weatherAPIKey,
		HTTPClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (h *Handler) HandleWeather(w http.ResponseWriter, r *http.Request) {
	// Accept GET requests
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Read path value using Go 1.22's path parameter extraction
	cep := r.PathValue("cep")
	if cep == "" {
		// Fallback to query parameter if not in path (for flexibility)
		cep = r.URL.Query().Get("cep")
	}

	// Validate CEP
	if !cepRegex.MatchString(cep) {
		http.Error(w, "invalid zipcode", http.StatusUnprocessableEntity)
		return
	}

	// 1. Fetch city name from ViaCEP (with manual span "fetch-cep")
	city, err := h.fetchCity(r.Context(), cep)
	if err != nil {
		if errors.Is(err, ErrZipcodeNotFound) {
			http.Error(w, "can not find zipcode", http.StatusNotFound)
			return
		}
		http.Error(w, fmt.Sprintf("Error fetching city: %v", err), http.StatusInternalServerError)
		return
	}

	// 2. Fetch current temperature from WeatherAPI (with manual span "fetch-weather")
	tempC, err := h.fetchTemperature(r.Context(), city)
	if err != nil {
		if errors.Is(err, ErrZipcodeNotFound) {
			http.Error(w, "can not find zipcode", http.StatusNotFound)
			return
		}
		http.Error(w, fmt.Sprintf("Error fetching temperature: %v", err), http.StatusInternalServerError)
		return
	}

	// 3. Convert temperatures
	tempF := tempC*1.8 + 32
	tempK := tempC + 273.15

	// Round to two decimal places
	tempF = math.Round(tempF*100) / 100
	tempK = math.Round(tempK*100) / 100

	// Respond with success JSON
	res := WeatherResponse{
		City:  city,
		TempC: tempC,
		TempF: tempF,
		TempK: tempK,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(res)
}

func (h *Handler) fetchCity(ctx context.Context, cep string) (string, error) {
	// Start manual span
	tracer := otel.Tracer("service-b")
	ctx, span := tracer.Start(ctx, "fetch-cep")
	defer span.End()

	reqURL := fmt.Sprintf("%s/ws/%s/json/", h.ViaCEPBaseURL, cep)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		return "", err
	}

	resp, err := h.HTTPClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusBadRequest {
		return "", ErrZipcodeNotFound
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("ViaCEP returned status code %d", resp.StatusCode)
	}

	var viaCEPResp ViaCEPResponse
	if err := json.NewDecoder(resp.Body).Decode(&viaCEPResp); err != nil {
		return "", err
	}

	if viaCEPResp.Erro != nil {
		switch v := viaCEPResp.Erro.(type) {
		case bool:
			if v {
				return "", ErrZipcodeNotFound
			}
		case string:
			if strings.ToLower(v) == "true" {
				return "", ErrZipcodeNotFound
			}
		}
	}

	city := strings.TrimSpace(viaCEPResp.Localidade)
	if city == "" {
		return "", ErrZipcodeNotFound
	}

	return city, nil
}

func (h *Handler) fetchTemperature(ctx context.Context, city string) (float64, error) {
	// Start manual span
	tracer := otel.Tracer("service-b")
	ctx, span := tracer.Start(ctx, "fetch-weather")
	defer span.End()

	if h.WeatherAPIKey == "" || h.WeatherAPIKey == "mock" {
		// Mock temperature if no key is configured, to make testing easy
		return 28.5, nil
	}

	escapedCity := url.QueryEscape(city)
	reqURL := fmt.Sprintf("%s/v1/current.json?key=%s&q=%s", h.WeatherAPIBaseURL, h.WeatherAPIKey, escapedCity)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		return 0, err
	}

	resp, err := h.HTTPClient.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		var errResp WeatherAPIResponse
		if err := json.NewDecoder(resp.Body).Decode(&errResp); err == nil && errResp.Error != nil {
			if errResp.Error.Code == 1006 {
				return 0, ErrZipcodeNotFound
			}
			return 0, fmt.Errorf("WeatherAPI error (code %d): %s", errResp.Error.Code, errResp.Error.Message)
		}
		return 0, fmt.Errorf("WeatherAPI returned status code %d", resp.StatusCode)
	}

	var weatherResp WeatherAPIResponse
	if err := json.NewDecoder(resp.Body).Decode(&weatherResp); err != nil {
		return 0, err
	}

	return weatherResp.Current.TempC, nil
}
