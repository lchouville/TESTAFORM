// TESTAFORM backend — minimal server exposing the login endpoint.
// Next increments: session/JWT handling, the rest of the API as the
// data model grows (see database/bibliotheque-donnees.html).
package main

import (
	"log"
	"net/http"
	"os"

	"github.com/lchouville/testaform/backend/internal/auth"
	"github.com/lchouville/testaform/backend/internal/db"
	"github.com/lchouville/testaform/backend/internal/httpx"
)

func main() {
	conn, err := db.Connect()
	if err != nil {
		log.Fatalf("database connection failed: %v", err)
	}
	defer conn.Close()

	// First league admin, only when ADMIN_EMAIL/ADMIN_PASSWORD are provided.
	if email, password := os.Getenv("ADMIN_EMAIL"), os.Getenv("ADMIN_PASSWORD"); email != "" && password != "" {
		created, err := auth.EnsureAdmin(conn, email, password)
		if err != nil {
			log.Fatalf("admin bootstrap failed: %v", err)
		}
		if created {
			log.Printf("league admin account created: %s", email)
		}
	}

	allowedOrigin := os.Getenv("ALLOWED_ORIGIN")
	if allowedOrigin == "" {
		log.Fatal("ALLOWED_ORIGIN must be set (the frontend's exact origin, e.g. http://localhost:5173)")
	}

	mux := http.NewServeMux()
	mux.Handle("/api/login", auth.LoginHandler(conn))

	handler := httpx.Chain(mux,
		httpx.SecurityHeaders,
		httpx.CORS(allowedOrigin),
		httpx.RequireJSON,
	)

	port := envOrDefault("APP_PORT", "8081")
	log.Printf("TESTAFORM backend listening on :%s (allowed origin: %s)", port, allowedOrigin)
	if err := http.ListenAndServe(":"+port, handler); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}

func envOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
