package internal

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"log"
	"math/big"
	"net"
	"net/http"
	"time"

	"github.com/bernardo-bruning/ollama-copilot/internal/adapters"
	"github.com/bernardo-bruning/ollama-copilot/internal/handlers"
	"github.com/bernardo-bruning/ollama-copilot/internal/middleware"
)

// Server is the main server struct.
type Server struct {
	PortSSL     string
	Port        string
	Certificate string
	Key         string
	Template    string
	Provider    string
	Token       string
	Model       string
	NumPredict  int
	NumCtx      int
	System      string
}

// Serve starts the server.
func (s *Server) Serve() {
	err := http.ListenAndServe(s.Port, s.mux())
	if err != nil {
		log.Fatalf("error listening: %s", err.Error())
	}
}

// ServeTLS starts the server with TLS.
func (s *Server) ServeTLS() {
	server := http.Server{
		Addr:      s.PortSSL,
		Handler:   s.mux(),
		TLSConfig: &tls.Config{Certificates: []tls.Certificate{}, MinVersion: tls.VersionTLS12},
	}

	if s.Certificate == "" || s.Key == "" {
		selfAssignCertificate, err := SelfAssignCertificate()
		if err != nil {
			log.Fatalf("error self assigning certificate: %s", err.Error())
		}

		server.TLSConfig.Certificates = append(server.TLSConfig.Certificates, selfAssignCertificate)
	}

	// Runnin with TLS
	err := server.ListenAndServeTLS(s.Certificate, s.Key)
	if err != nil {
		log.Fatalf("error listening: %s", err.Error())
	}
}

// SelfAssignCertificate generates a self-signed certificate for localhost.
func SelfAssignCertificate() (tls.Certificate, error) {
	private, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return tls.Certificate{}, err
	}

	template := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject: pkix.Name{
			CommonName: "localhost",
		},
		NotBefore:   time.Now(),
		NotAfter:    time.Now().AddDate(30, 0, 0),
		DNSNames:    []string{"localhost"},
		IPAddresses: []net.IP{net.ParseIP("127.0.0.1"), net.ParseIP("::1")},
		KeyUsage:    x509.KeyUsageKeyEncipherment | x509.KeyUsageDigitalSignature | x509.KeyUsageCertSign,
		ExtKeyUsage: []x509.ExtKeyUsage{
			x509.ExtKeyUsageServerAuth,
		},
		BasicConstraintsValid: true,
		IsCA:                  true,
	}

	cert, err := x509.CreateCertificate(rand.Reader, template, template, private.Public(), private)

	return tls.Certificate{
		Certificate: [][]byte{cert},
		PrivateKey:  private,
	}, err
}

// mux returns the main mux for the server.
func (s *Server) mux() http.Handler {
	provider, err := adapters.NewProvider(s.Provider, s.Model, s.Token, s.NumPredict, s.NumCtx, s.System, s.Template)
	if err != nil {
		log.Fatalf("error initialize api: %s", err.Error())
		return nil
	}

	mux := http.NewServeMux()

	completionHandler := handlers.NewCompletionHandler(provider)

	mux.Handle("/health", handlers.NewHealthHandler())
	mux.Handle("/copilot_internal/user", handlers.NewUserHandler())
	mux.Handle("/copilot_internal/v2/token", handlers.NewTokenHandler())
	mux.Handle("/v1/engines/copilot-codex/completions", completionHandler)
	mux.Handle("/v1/engines/chat-control/completions", completionHandler)
	mux.Handle("/v1/engines/gpt-4o-copilot/completions", completionHandler)
	mux.Handle("/v1/engines/gpt-41-copilot/completions", completionHandler)

	return middleware.LogMiddleware(middleware.GithubHeaderMiddleware(mux))
}
