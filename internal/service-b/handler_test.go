package service_b

import (
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestTempConversions(t *testing.T) {
	// Formula check
	tempC := 28.5
	tempF := tempC*1.8 + 32
	tempK := tempC + 273.15

	tempF = math.Round(tempF*100) / 100
	tempK = math.Round(tempK*100) / 100

	if tempF != 83.3 {
		t.Errorf("expected tempF to be 83.3, got %f", tempF)
	}

	if tempK != 301.65 {
		t.Errorf("expected tempK to be 301.65, got %f", tempK)
	}
}

func TestHandleWeather_Validation(t *testing.T) {
	tests := []struct {
		name           string
		cep            string
		expectedStatus int
		expectedBody   string
	}{
		{
			name:           "Invalid format - too short",
			cep:            "12345",
			expectedStatus: http.StatusUnprocessableEntity,
			expectedBody:   "invalid zipcode",
		},
		{
			name:           "Invalid format - letters",
			cep:            "1234567a",
			expectedStatus: http.StatusUnprocessableEntity,
			expectedBody:   "invalid zipcode",
		},
		{
			name:           "Valid format but offline API - will succeed in mock mode",
			cep:            "29902555",
			expectedStatus: http.StatusOK,
			expectedBody:   "São Paulo", // Since mock mode returns 28.5 and "São Paulo"
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := NewHandler("") // empty/mock mode

			req, err := http.NewRequest(http.MethodGet, "/weather/"+tt.cep, nil)
			if err != nil {
				t.Fatalf("failed to create request: %v", err)
			}
			// Simulate path parameters (Go 1.22 context path values)
			req.SetPathValue("cep", tt.cep)

			rr := httptest.NewRecorder()
			h.HandleWeather(rr, req)

			if rr.Code != tt.expectedStatus {
				t.Errorf("expected status %d, got %d", tt.expectedStatus, rr.Code)
			}

			if rr.Code == http.StatusOK {
				var resp WeatherResponse
				if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
					t.Fatalf("failed to decode response: %v", err)
				}
				if resp.TempC != 28.5 {
					t.Errorf("expected mock TempC to be 28.5, got %f", resp.TempC)
				}
				if resp.TempF != 83.3 {
					t.Errorf("expected mock TempF to be 83.3, got %f", resp.TempF)
				}
				if resp.TempK != 301.65 {
					t.Errorf("expected mock TempK to be 301.65, got %f", resp.TempK)
				}
			} else {
				body := rr.Body.String()
				if tt.expectedBody != "" && !jsonContainsString(body, tt.expectedBody) {
					t.Errorf("expected body %q to contain %q", body, tt.expectedBody)
				}
			}
		})
	}
}

func jsonContainsString(body, pattern string) bool {
	return len(body) >= len(pattern) && (body == pattern || body == pattern+"\n")
}
