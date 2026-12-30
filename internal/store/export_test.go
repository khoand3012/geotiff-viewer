package store

import "time"

// SetTimeout shortens the time limit of a store, so that a test is fast.
func SetTimeout(s *Store, d time.Duration) {
	s.timeout = d
}
