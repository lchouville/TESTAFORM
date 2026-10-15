// Package contact serves the contact form: signed-in users write to the
// league, the league admin reads the messages in the app (no mail server
// yet). Table contact_message.
package contact

import (
	"database/sql"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/lchouville/testaform/backend/internal/auth"
	"github.com/lchouville/testaform/backend/internal/httpx"
)

// maxPerHour caps the messages one account can send in an hour.
const maxPerHour = 5

type newMessage struct {
	Subject string `json:"subject"`
	Body    string `json:"body"`
}

// validate trims the fields and returns a French message for the first
// invalid one ("" when everything is fine).
func (m *newMessage) validate() string {
	m.Subject, m.Body = strings.TrimSpace(m.Subject), strings.TrimSpace(m.Body)
	switch {
	case m.Subject == "":
		return "L'objet est obligatoire"
	case utf8.RuneCountInString(m.Subject) > 150:
		return "Objet trop long (150 caractères maximum)"
	case m.Body == "":
		return "Le message est obligatoire"
	case utf8.RuneCountInString(m.Body) > 5000:
		return "Message trop long (5 000 caractères maximum)"
	}
	return ""
}

// Send handles POST /api/contact-messages. Name and e-mail come from the
// signed-in account, so the admin can always reply. Wrap it with
// RequireRole.
func Send(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var m newMessage
		if !httpx.DecodeJSON(w, r, &m) {
			return
		}
		if msg := m.validate(); msg != "" {
			httpx.WriteJSONError(w, http.StatusBadRequest, msg)
			return
		}

		u := auth.CurrentUser(r)
		var recent int
		err := db.QueryRow(`
			SELECT COUNT(*) FROM contact_message
			WHERE sender_id = ? AND created_at > NOW() - INTERVAL 1 HOUR
		`, u.ID).Scan(&recent)
		if err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}
		if recent >= maxPerHour {
			httpx.WriteJSONError(w, http.StatusTooManyRequests, "Vous avez envoyé plusieurs messages récemment : réessayez dans une heure")
			return
		}

		var id string
		if err := db.QueryRow(`SELECT UUID()`).Scan(&id); err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}
		_, err = db.Exec(`
			INSERT INTO contact_message (id, subject, body, sender_name, sender_email, sender_id)
			VALUES (?, ?, ?, ?, ?, ?)
		`, id, m.Subject, m.Body, strings.TrimSpace(u.FirstName+" "+u.LastName), u.Email, u.ID)
		if err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}

		httpx.WriteJSON(w, http.StatusCreated, map[string]string{"id": id})
	}
}

type messageRow struct {
	ID           string `json:"id"`
	Subject      string `json:"subject"`
	Body         string `json:"body"`
	SenderName   string `json:"sender_name"`
	SenderEmail  string `json:"sender_email"`
	Organization string `json:"organization"`
	Status       string `json:"status"`
	CreatedAt    string `json:"created_at"`
}

// List returns GET /api/contact-messages: every message, newest first,
// with the sender's structure when they still have one. League admin only.
func List(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		rows, err := db.Query(`
			SELECT m.id, m.subject, m.body, m.sender_name, m.sender_email, COALESCE(o.name, ''), m.status, m.created_at
			FROM contact_message m
			LEFT JOIN app_user u ON u.id = m.sender_id
			LEFT JOIN organization o ON o.id = u.organization_id
			ORDER BY m.created_at DESC
		`)
		if err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}
		defer rows.Close()

		res := []messageRow{}
		for rows.Next() {
			var (
				m  messageRow
				at time.Time
			)
			if err := rows.Scan(&m.ID, &m.Subject, &m.Body, &m.SenderName, &m.SenderEmail, &m.Organization, &m.Status, &at); err != nil {
				httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
				return
			}
			m.CreatedAt = at.Format(time.RFC3339)
			res = append(res, m)
		}
		if err := rows.Err(); err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}

		httpx.WriteJSON(w, http.StatusOK, res)
	}
}

// SetStatus handles PUT /api/contact-messages/{id} with {"status": "new"
// or "handled"}: marks a message as handled, or reopens it. League admin
// only.
func SetStatus(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Status string `json:"status"`
		}
		if !httpx.DecodeJSON(w, r, &in) {
			return
		}
		if in.Status != "new" && in.Status != "handled" {
			httpx.WriteJSONError(w, http.StatusBadRequest, "Statut invalide")
			return
		}

		// Existence checked first: MySQL counts only changed rows.
		id := r.PathValue("id")
		var exists bool
		if err := db.QueryRow(`SELECT EXISTS (SELECT 1 FROM contact_message WHERE id = ?)`, id).Scan(&exists); err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}
		if !exists {
			httpx.WriteJSONError(w, http.StatusNotFound, "message not found")
			return
		}

		_, err := db.Exec(`
			UPDATE contact_message
			SET status = ?, handled_at = IF(? = 'handled', COALESCE(handled_at, NOW()), NULL)
			WHERE id = ?
		`, in.Status, in.Status, id)
		if err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}

// Delete handles DELETE /api/contact-messages/{id}. League admin only.
func Delete(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		res, err := db.Exec(`DELETE FROM contact_message WHERE id = ?`, r.PathValue("id"))
		if err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}
		if n, err := res.RowsAffected(); err != nil || n == 0 {
			httpx.WriteJSONError(w, http.StatusNotFound, "message not found")
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}
