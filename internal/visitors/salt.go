package visitors

import (
	"crypto/rand"
	"sync"
	"time"
)

// How long a salt names visitors: a day, from midnight UTC, so a reader is one visitor for the day and another the
// next; and how many random bytes a salt is, as many as SHA-256 hashes at once
const (
	saltDay   = 24 * time.Hour
	saltBytes = 32
)

// dailySalt is the key a day's visitors are named under, made at random as the day's first visitor comes and kept in
// memory alone, so a restart names the rest of its day's visitors anew.
type dailySalt struct {
	mutex sync.Mutex
	day   time.Time
	key   []byte
}

// keyOf is the salt of a moment's day, made where the day has none yet; the day before's is let go then.
func (salt *dailySalt) keyOf(moment time.Time) []byte {
	day := moment.UTC().Truncate(saltDay)
	salt.mutex.Lock()
	defer salt.mutex.Unlock()
	if !day.Equal(salt.day) {
		salt.day, salt.key = day, make([]byte, saltBytes)
		// rand.Read never fails, as its docs say: it crashes the program where the system has no randomness
		_, _ = rand.Read(salt.key)
	}
	return salt.key
}
