package sessions

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
)

// TEMP: remplacé au merge (agent token).
func ParticipantIDByToken(db *sql.DB, token string) (id string, err error) {
	h := sha256.Sum256([]byte(token))
	err = db.QueryRow(`SELECT id FROM participant WHERE access_token_hash = ?`, hex.EncodeToString(h[:])).Scan(&id)
	return id, err
}
