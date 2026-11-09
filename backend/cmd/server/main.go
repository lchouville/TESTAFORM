// TESTAFORM backend — JSON API for the React frontend: authentication,
// dashboard, sessions/participants and the test catalog. The data model
// is described in database/bibliotheque-donnees.html.
package main

import (
	"log"
	"net/http"
	"os"

	"github.com/lchouville/testaform/backend/internal/api"
	"github.com/lchouville/testaform/backend/internal/auth"
	"github.com/lchouville/testaform/backend/internal/db"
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

	// Secure cookies by default; COOKIE_SECURE=false only for local http://.
	cookies := auth.CookieOptions{Secure: os.Getenv("COOKIE_SECURE") != "false"}

	handler := api.NewHandler(conn, allowedOrigin, cookies)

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
