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
	)

	row := db.QueryRow(`
		SELECT u.id, u.first_name, u.last_name, u.email, u.password_hash, u.is_active, r.name
		FROM app_user u
		JOIN role r ON r.id = u.role_id
		WHERE u.email = ?
	`, email)

	if err := row.Scan(&u.ID, &u.FirstName, &u.LastName, &u.Email, &passwordHash, &isActive, &u.Role); err != nil {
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

	return u, nil
}
