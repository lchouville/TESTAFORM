// Package api wires every handler and middleware into the HTTP handler
// served by cmd/server. Keeping the routing here (and not in main) lets the
// integration tests run the exact same routes, roles and middlewares.
package api

import (
	"database/sql"
	"net/http"

	"github.com/lchouville/testaform/backend/internal/auth"
	"github.com/lchouville/testaform/backend/internal/contact"
	"github.com/lchouville/testaform/backend/internal/dashboard"
	"github.com/lchouville/testaform/backend/internal/httpx"
	"github.com/lchouville/testaform/backend/internal/sessions"
	"github.com/lchouville/testaform/backend/internal/settings"
	"github.com/lchouville/testaform/backend/internal/tests"
)

// NewHandler returns the API with its security middlewares applied.
func NewHandler(conn *sql.DB, allowedOrigin string, cookies auth.CookieOptions) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/api/login", auth.LoginHandler(conn, cookies))
	mux.Handle("/api/logout", auth.LogoutHandler(conn, cookies))
	mux.Handle("/api/me", auth.RequireSession(conn, auth.MeHandler()))
	mux.Handle("GET /api/progress", dashboard.PublicHandler(conn))
	mux.Handle("GET /api/p/{token}/sheet", sessions.PublicSheet(conn))
	mux.Handle("GET /api/p/{token}/sheet.pdf", sessions.PublicSheetPDF(conn))
	mux.Handle("GET /api/p/{token}/history", sessions.PublicHistory(conn))
	mux.Handle("/api/dashboard", auth.RequireRole(conn, dashboard.Handler(conn), "league_admin", "delegate_user"))

	// Sessions and participants: the accountant may consult them (CDC §5.4),
	// delegates are limited to their own structure inside the handlers.
	mux.Handle("/api/sessions", auth.RequireRole(conn, sessions.ListSessions(conn), "league_admin", "delegate_user", "accountant_reader"))
	mux.Handle("GET /api/sessions/{id}", auth.RequireRole(conn, sessions.GetSession(conn), "league_admin", "delegate_user"))
	mux.Handle("POST /api/sessions", auth.RequireRole(conn, sessions.CreateSession(conn), "league_admin", "delegate_user"))
	mux.Handle("PUT /api/sessions/{id}", auth.RequireRole(conn, sessions.UpdateSession(conn), "league_admin", "delegate_user"))
	mux.Handle("DELETE /api/sessions/{id}", auth.RequireRole(conn, sessions.DeleteSession(conn), "league_admin", "delegate_user"))
	mux.Handle("GET /api/groups", auth.RequireRole(conn, sessions.ListGroups(conn), "league_admin", "delegate_user", "accountant_reader"))
	mux.Handle("POST /api/groups", auth.RequireRole(conn, sessions.CreateGroup(conn), "league_admin", "delegate_user"))
	mux.Handle("GET /api/sessions/{id}/groups", auth.RequireRole(conn, sessions.ListSessionGroups(conn), "league_admin", "delegate_user"))
	mux.Handle("PUT /api/sessions/{id}/groups", auth.RequireRole(conn, sessions.SetSessionGroups(conn), "league_admin", "delegate_user"))
	mux.Handle("GET /api/sessions/{id}/participants", auth.RequireRole(conn, sessions.ListSessionParticipants(conn), "league_admin", "delegate_user", "accountant_reader"))
	mux.Handle("POST /api/sessions/{id}/participants", auth.RequireRole(conn, sessions.AddSessionParticipant(conn), "league_admin", "delegate_user"))
	mux.Handle("DELETE /api/sessions/{id}/participants/{pid}", auth.RequireRole(conn, sessions.RemoveSessionParticipant(conn), "league_admin", "delegate_user"))
	mux.Handle("PUT /api/groups/{id}", auth.RequireRole(conn, sessions.UpdateGroup(conn), "league_admin", "delegate_user"))
	mux.Handle("DELETE /api/groups/{id}", auth.RequireRole(conn, sessions.DeleteGroup(conn), "league_admin", "delegate_user"))
	mux.Handle("GET /api/groups/{id}/members", auth.RequireRole(conn, sessions.ListGroupMembers(conn), "league_admin", "delegate_user"))
	mux.Handle("PUT /api/groups/{id}/members", auth.RequireRole(conn, sessions.SetGroupMembers(conn), "league_admin", "delegate_user"))
	mux.Handle("GET /api/organizations", auth.RequireRole(conn, sessions.Organizations(conn), "league_admin"))
	mux.Handle("/api/participants", auth.RequireRole(conn, sessions.ListParticipants(conn), "league_admin", "delegate_user", "accountant_reader"))
	mux.Handle("POST /api/participants", auth.RequireRole(conn, sessions.CreateParticipant(conn), "league_admin", "delegate_user"))
	mux.Handle("GET /api/participants/{id}", auth.RequireRole(conn, sessions.GetParticipant(conn), "league_admin", "delegate_user"))
	mux.Handle("GET /api/participants/{id}/sheet", auth.RequireRole(conn, sessions.GetParticipantSheet(conn), "league_admin", "delegate_user"))
	mux.Handle("GET /api/participants/{id}/sheet.pdf", auth.RequireRole(conn, sessions.GetParticipantSheetPDF(conn), "league_admin", "delegate_user"))
	mux.Handle("GET /api/sessions/{id}/export.csv", auth.RequireRole(conn, sessions.ExportSessionCSV(conn), "league_admin", "delegate_user", "accountant_reader"))
	mux.Handle("GET /api/sessions/{id}/export.xlsx", auth.RequireRole(conn, sessions.ExportSessionXLSX(conn), "league_admin", "delegate_user", "accountant_reader"))
	mux.Handle("GET /api/sessions/export.csv", auth.RequireRole(conn, sessions.ExportSessions(conn, "csv"), "league_admin", "delegate_user", "accountant_reader"))
	mux.Handle("GET /api/sessions/export.xlsx", auth.RequireRole(conn, sessions.ExportSessions(conn, "xlsx"), "league_admin", "delegate_user", "accountant_reader"))
	mux.Handle("POST /api/sessions/import", auth.RequireRole(conn, sessions.ImportSessions(conn), "league_admin", "delegate_user"))
	mux.Handle("GET /api/participants/export.csv", auth.RequireRole(conn, sessions.ExportParticipants(conn, "csv"), "league_admin", "delegate_user"))
	mux.Handle("GET /api/participants/export.xlsx", auth.RequireRole(conn, sessions.ExportParticipants(conn, "xlsx"), "league_admin", "delegate_user"))
	mux.Handle("POST /api/participants/import", auth.RequireRole(conn, sessions.ImportStructureParticipants(conn), "league_admin", "delegate_user"))
	mux.Handle("PUT /api/participants/{id}", auth.RequireRole(conn, sessions.UpdateParticipant(conn), "league_admin", "delegate_user"))
	mux.Handle("DELETE /api/participants/{id}", auth.RequireRole(conn, sessions.DeleteParticipant(conn), "league_admin", "delegate_user"))
	mux.Handle("POST /api/participants/{id}/access-token", auth.RequireRole(conn, sessions.NewAccessToken(conn, allowedOrigin), "league_admin", "delegate_user"))
	mux.Handle("GET /api/p/{token}", sessions.ParticipantByToken(conn)) // public: the token is the credential
	mux.Handle("POST /api/sessions/{id}/participants/import", auth.RequireRole(conn, sessions.ImportParticipants(conn), "league_admin", "delegate_user"))
	mux.Handle("GET /api/sessions/{id}/entry", auth.RequireRole(conn, sessions.GetEntrySheet(conn), "league_admin", "delegate_user"))
	mux.Handle("PUT /api/sessions/{id}/results", auth.RequireRole(conn, sessions.SaveResult(conn), "league_admin", "delegate_user"))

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
	mux.Handle("GET /api/tests/export.csv", auth.RequireRole(conn, tests.ExportTests(conn, "csv"), "league_admin", "delegate_user"))
	mux.Handle("GET /api/tests/export.xlsx", auth.RequireRole(conn, tests.ExportTests(conn, "xlsx"), "league_admin", "delegate_user"))
	mux.Handle("POST /api/tests/import", auth.RequireRole(conn, tests.ImportTests(conn), "league_admin"))
	mux.Handle("GET /api/grids/export.csv", auth.RequireRole(conn, tests.ExportGrids(conn, "csv"), "league_admin", "delegate_user"))
	mux.Handle("GET /api/grids/export.xlsx", auth.RequireRole(conn, tests.ExportGrids(conn, "xlsx"), "league_admin", "delegate_user"))
	mux.Handle("POST /api/grids/import", auth.RequireRole(conn, tests.ImportGrids(conn), "league_admin"))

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

	return handler
}
