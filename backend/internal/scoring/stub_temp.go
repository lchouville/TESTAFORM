package scoring

import "database/sql"

// TEMP: remplacé au merge (agent score).
func ParticipantStars(db *sql.DB, participantID string) (stars int, ok bool, err error) {
	return 0, false, nil
}
