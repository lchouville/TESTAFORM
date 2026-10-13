package auth

import (
	"database/sql"
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

// EnsureAdmin creates the first league admin account when none exists yet.
// The password is hashed here because MySQL cannot produce bcrypt hashes,
// which is why seed.sql cannot insert this account itself. It does nothing
// once any league_admin exists, so changing ADMIN_PASSWORD afterwards has
// no effect on an existing database.
func EnsureAdmin(db *sql.DB, email, password string) (created bool, err error) {
	var count int
	if err := db.QueryRow(`
		SELECT COUNT(*)
		FROM app_user u
		JOIN role r ON r.id = u.role_id
		WHERE r.name = 'league_admin'
	`).Scan(&count); err != nil {
		return false, fmt.Errorf("count admins: %w", err)
	}
	if count > 0 {
		return false, nil
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return false, fmt.Errorf("hash password: %w", err)
	}

	if _, err := db.Exec(`
		INSERT INTO app_user (last_name, first_name, email, password_hash, role_id)
		SELECT 'Ligue', 'Admin', ?, ?, id
		FROM role WHERE name = 'league_admin'
	`, email, string(hash)); err != nil {
		return false, fmt.Errorf("insert admin: %w", err)
	}

	return true, nil
}
