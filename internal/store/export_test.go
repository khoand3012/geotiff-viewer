package store

import (
	"database/sql"
	"time"
)

// SetTimeout shortens the time limit of a store, so that a test is fast.
func SetTimeout(s *Store, d time.Duration) {
	s.timeout = d
}

// Stats shows the connections of a store.
func Stats(s *Store) sql.DBStats {
	return s.db.Stats()
}
