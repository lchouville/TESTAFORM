// TESTAFORM backend — JSON API for the React frontend: authentication,
// dashboard, sessions/participants and the test catalog. The data model
// is described in database/bibliotheque-donnees.html.
package main

import (
	"log"
	"net/http"
	"os"

	"github.com/lchouville/testaform/backend/internal/auth"
	"github.com/lchouville/testaform/backend/internal/contact"
	"github.com/lchouville/testaform/backend/internal/dashboard"
	"github.com/lchouville/testaform/backend/internal/db"
	"github.com/lchouville/testaform/backend/internal/httpx"
	"github.com/lchouville/testaform/backend/internal/sessions"
	"github.com/lchouville/testaform/backend/internal/settings"
	"github.com/lchouville/testaform/backend/internal/tests"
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

	mux := http.NewServeMux()
	mux.Handle("/api/login", auth.LoginHandler(conn, cookies))
	mux.Handle("/api/logout", auth.LogoutHandler(conn, cookies))
	mux.Handle("/api/me", auth.RequireSession(conn, auth.MeHandler()))
	mux.Handle("/api/dashboard", auth.RequireRole(conn, dashboard.Handler(conn), "league_admin", "delegate_user"))

	// Sessions and participants: the accountant may consult them (CDC §5.4),
	// delegates are limited to their own structure inside the handlers.
	mux.Handle("/api/sessions", auth.RequireRole(conn, sessions.ListSessions(conn), "league_admin", "delegate_user", "accountant_reader"))
	mux.Handle("GET /api/sessions/{id}", auth.RequireRole(conn, sessions.GetSession(conn), "league_admin", "delegate_user"))
	mux.Handle("POST /api/sessions", auth.RequireRole(conn, sessions.CreateSession(conn), "league_admin", "delegate_user"))
	mux.Handle("PUT /api/sessions/{id}", auth.RequireRole(conn, sessions.UpdateSession(conn), "league_admin", "delegate_user"))
	mux.Handle("DELETE /api/sessions/{id}", auth.RequireRole(conn, sessions.DeleteSession(conn), "league_admin", "delegate_user"))
	mux.Handle("GET /api/organizations", auth.RequireRole(conn, sessions.Organizations(conn), "league_admin"))
	mux.Handle("/api/participants", auth.RequireRole(conn, sessions.ListParticipants(conn), "league_admin", "delegate_user", "accountant_reader"))
	mux.Handle("POST /api/participants", auth.RequireRole(conn, sessions.CreateParticipant(conn), "league_admin", "delegate_user"))
	mux.Handle("GET /api/participants/{id}", auth.RequireRole(conn, sessions.GetParticipant(conn), "league_admin", "delegate_user"))
	mux.Handle("PUT /api/participants/{id}", auth.RequireRole(conn, sessions.UpdateParticipant(conn), "league_admin", "delegate_user"))
	mux.Handle("DELETE /api/participants/{id}", auth.RequireRole(conn, sessions.DeleteParticipant(conn), "league_admin", "delegate_user"))

	// Tests and scoring grids: never shown to the accountant (CDC §5.4).
	mux.Handle("/api/tests", auth.RequireRole(conn, tests.List(conn), "league_admin", "delegate_user"))
	mux.Handle("/api/tests/{id}", auth.RequireRole(conn, tests.Detail(conn), "league_admin", "delegate_user"))
	mux.Handle("POST /api/tests", auth.RequireRole(conn, tests.Create(conn), "league_admin"))
	mux.Handle("PUT /api/tests/{id}", auth.RequireRole(conn, tests.Update(conn), "league_admin"))
	mux.Handle("DELETE /api/tests/{id}", auth.RequireRole(conn, tests.Delete(conn), "league_admin"))
	mux.Handle("GET /api/qualities", auth.RequireRole(conn, tests.Qualities(conn), "league_admin"))
	mux.Handle("GET /api/grid-options", auth.RequireRole(conn, tests.GridOptions(conn), "league_admin"))
	mux.Handle("POST /api/tests/{id}/grids", auth.RequireRole(conn, tests.CreateGrid(conn), "league_admin"))
	mux.Handle("PUT /api/grids/{id}", auth.RequireRole(conn, tests.UpdateGrid(conn), "league_admin"))
	mux.Handle("DELETE /api/grids/{id}", auth.RequireRole(conn, tests.DeleteGrid(conn), "league_admin"))

	// Site settings: read by every signed-in role (footer, contact), edited
	// by the league admin only.
	mux.Handle("GET /api/settings", auth.RequireRole(conn, settings.Get(conn), "league_admin", "delegate_user", "accountant_reader"))
	mux.Handle("PUT /api/settings", auth.RequireRole(conn, settings.Update(conn), "league_admin"))

	// Contact form: every signed-in role writes, the league admin reads.
	mux.Handle("POST /api/contact-messages", auth.RequireRole(conn, contact.Send(conn), "league_admin", "delegate_user", "accountant_reader"))
	mux.Handle("GET /api/contact-messages", auth.RequireRole(conn, contact.List(conn), "league_admin"))
	mux.Handle("PUT /api/contact-messages/{id}", auth.RequireRole(conn, contact.SetStatus(conn), "league_admin"))
	mux.Handle("DELETE /api/contact-messages/{id}", auth.RequireRole(conn, contact.Delete(conn), "league_admin"))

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
