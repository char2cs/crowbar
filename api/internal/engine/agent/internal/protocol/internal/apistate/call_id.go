package apistate

import (
	"crypto/rand"
	"encoding/hex"
	"log/slog"
)

const (
	CallIDKey = "call_id"
	callIDLen = 16
)

func NewCallID() string {
	var raw [callIDLen]byte
	if _, err := rand.Read(raw[:]); err != nil {
		slog.Warn("apidriver: call id entropy", "err", err)
	}
	return hex.EncodeToString(raw[:])
}
