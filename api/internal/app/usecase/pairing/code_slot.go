package pairing

import (
	"crypto/rand"
	"crypto/subtle"
	"fmt"
	"log/slog"
	"math/big"
	"sync"
	"time"
)

const (
	codeDigits        = 6
	codeSpace         = 1_000_000
	maxFailedRedeems  = 10
	burnedCodeMessage = "pairing: code burned after repeated wrong guesses; mint a new one with `crowbar pair`"
)

type codeSlot struct {
	mu       sync.Mutex
	code     string
	expires  time.Time
	failures int
}

func (s *codeSlot) issue(
	code string,
	expires time.Time,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.code, s.expires, s.failures = code, expires, 0
}

func (s *codeSlot) claim(
	code string,
	now time.Time,
) (
	claimed string,
	claimedExpiry time.Time,
	err error,
) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.code == "" {
		return "", time.Time{}, ErrNoCode
	}
	if !s.matches(code) {
		return "", time.Time{}, s.recordWrongGuess()
	}
	if now.After(s.expires) {
		return "", time.Time{}, ErrCodeExpired
	}
	claimed, claimedExpiry = s.code, s.expires
	s.code, s.expires = "", time.Time{}
	return claimed, claimedExpiry, nil
}

func (s *codeSlot) restore(
	code string,
	expires time.Time,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.code == "" {
		s.code, s.expires = code, expires
	}
}

func (s *codeSlot) matches(guess string) bool {
	return subtle.ConstantTimeCompare([]byte(s.code), []byte(guess)) == 1
}

func (s *codeSlot) recordWrongGuess() error {
	s.failures++
	if s.failures >= maxFailedRedeems {
		s.code, s.expires = "", time.Time{}
		slog.Warn(burnedCodeMessage)
	}
	return ErrBadCode
}

func newCode() (
	value string,
	err error,
) {
	n, err := rand.Int(rand.Reader, big.NewInt(codeSpace))
	if err != nil {
		return "", fmt.Errorf("pairing: entropy: %w", err)
	}
	return fmt.Sprintf("%0*d", codeDigits, n.Int64()), nil
}
