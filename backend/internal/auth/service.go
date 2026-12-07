// Package auth implements login against the app_user/role tables.
package auth

import (
	"database/sql"
	"errors"

	"golang.org/x/crypto/bcrypt"
)

// ErrInvalidCredentials is returned when the email/password pair does not
// match an active account.
var ErrInvalidCredentials = errors.New("invalid credentials")

// User is the subset of app_user data returned after a successful login.
type User struct {
	ID        string
	FirstName string
	LastName  string
	Email     string
	Role      string

	// Organization the user belongs to; empty for the league admin and the
	// accountant, who are not attached to a structure.
	OrganizationID   string
	OrganizationName string
}

// Scope tells data handlers which structure the user is limited to: a
// delegate only sees their own structure's sessions and participants
// (CDC §5.2), the other roles see every structure. A delegate without a
// structure gets limited=true with an empty ID, which matches nothing.
//
// Use it as `WHERE (? = FALSE OR organization_id = ?)` with (limited, orgID).
func (u User) Scope() (limited bool, orgID string) {
	return u.Role == "delegate_user", u.OrganizationID
}

// Login checks the given email/password against app_user and role, and
// returns the matching user when the account is active and the password
// hash matches. Participants have no password_hash (§7.2, link/QR access)
// and can never log in through this path.
func Login(db *sql.DB, email, password string) (User, error) {
	var (
		u            User
		passwordHash sql.NullString
		isActive     bool
		orgID        sql.NullString
		orgName      sql.NullString
	)

	row := db.QueryRow(`
		SELECT u.id, u.first_name, u.last_name, u.email, u.password_hash, u.is_active, r.name, o.id, o.name
		FROM app_user u
		JOIN role r ON r.id = u.role_id
		LEFT JOIN organization o ON o.id = u.organization_id
		WHERE u.email = ?
	`, email)

	if err := row.Scan(&u.ID, &u.FirstName, &u.LastName, &u.Email, &passwordHash, &isActive, &u.Role, &orgID, &orgName); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return User{}, ErrInvalidCredentials
		}
		return User{}, err
	}

	if !isActive || !passwordHash.Valid {
		return User{}, ErrInvalidCredentials
	}

	if err := bcrypt.CompareHashAndPassword([]byte(passwordHash.String), []byte(password)); err != nil {
		return User{}, ErrInvalidCredentials
	}

	u.OrganizationID, u.OrganizationName = orgID.String, orgName.String
	return u, nil
}
