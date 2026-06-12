package service_a

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHandleWeather_Validation(t *testing.T) {
	tests := []struct {
		name           string
		method         string
		payload        string
		expectedStatus int
		expectedBody   string
	}{
		{
			name:           "Valid Zipcode format - just structure validation since Service B isn't running",
			method:         "POST",
			payload:        `{"cep":"29902555"}`,
			expectedStatus: http.StatusBadGateway, // Service B is not running, so bad gateway is expected on forward
			expectedBody:   "Failed to contact Service B",
		},
		{
			name:           "Invalid method GET",
			method:         "GET",
			payload:        `{"cep":"29902555"}`,
			expectedStatus: http.StatusMethodNotAllowed,
			expectedBody:   "Method not allowed",
		},
		{
			name:           "Invalid format - letters",
			method:         "POST",
			payload:        `{"cep":"2990a555"}`,
			expectedStatus: http.StatusUnprocessableEntity,
			expectedBody:   "invalid zipcode",
		},
		{
			name:           "Invalid format - short length",
			method:         "POST",
			payload:        `{"cep":"29902"}`,
			expectedStatus: http.StatusUnprocessableEntity,
			expectedBody:   "invalid zipcode",
		},
		{
			name:           "Invalid format - long length",
			method:         "POST",
			payload:        `{"cep":"299025555"}`,
			expectedStatus: http.StatusUnprocessableEntity,
			expectedBody:   "invalid zipcode",
		},
		{
			name:           "Invalid type - number",
			method:         "POST",
			payload:        `{"cep":29902555}`,
			expectedStatus: http.StatusUnprocessableEntity,
			expectedBody:   "invalid zipcode",
		},
		{
			name:           "Invalid json structure",
			method:         "POST",
			payload:        `{"cep"`,
			expectedStatus: http.StatusUnprocessableEntity,
			expectedBody:   "invalid zipcode",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := NewHandler("http://localhost:8081") // target offline

			req, err := http.NewRequest(tt.method, "/", bytes.NewBufferString(tt.payload))
			if err != nil {
				t.Fatalf("failed to create request: %v", err)
			}

			rr := httptest.NewRecorder()
			h.HandleWeather(rr, req)

			if rr.Code != tt.expectedStatus {
				t.Errorf("expected status %d, got %d", tt.expectedStatus, rr.Code)
			}

			body := bytes.TrimSpace(rr.Body.Bytes())
			if tt.expectedBody != "" && !bytes.Contains(body, []byte(tt.expectedBody)) {
				t.Errorf("expected body to contain %q, got %q", tt.expectedBody, string(body))
			}
		})
	}
}
