package handlers_test

import (
	"crypto/x509"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/bernardo-bruning/ollama-copilot/internal"
	"github.com/bernardo-bruning/ollama-copilot/internal/handlers"
)

func TestTokenHandler_ServeHTTP(t *testing.T) {
	handler := handlers.NewTokenHandler()

	req := httptest.NewRequest(http.MethodGet, "/copilot_internal/v2/token", nil)
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status code %d, got %d", http.StatusOK, w.Code)
	}

	var token handlers.TokenResponse
	if err := json.NewDecoder(w.Body).Decode(&token); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	expected := handlers.Token()

	if !reflect.DeepEqual(token, expected) {
		t.Errorf("expected response to be %v, got %v", expected, token)
	}
}

func TestSelfAssignCertificate_IsCA(t *testing.T) {
	cert, err := internal.SelfAssignCertificate()
	if err != nil {
		t.Fatalf("failed to generate self-signed certificate: %v", err)
	}

	if len(cert.Certificate) != 1 {
		t.Fatalf("expected a single certificate, got %d", len(cert.Certificate))
	}

	parsed, err := x509.ParseCertificate(cert.Certificate[0])
	if err != nil {
		t.Fatalf("failed to parse generated certificate: %v", err)
	}

	if !parsed.BasicConstraintsValid || !parsed.IsCA {
		t.Errorf("expected generated certificate to be a valid CA, got BasicConstraintsValid=%v IsCA=%v", parsed.BasicConstraintsValid, parsed.IsCA)
	}
}
