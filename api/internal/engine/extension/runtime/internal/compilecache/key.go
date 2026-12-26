package compilecache

import (
	"crypto/sha256"
	"encoding/hex"
)

func validKey(sha string) bool {
	if len(sha) != hex.EncodedLen(sha256.Size) {
		return false
	}
	_, err := hex.DecodeString(sha)
	return err == nil
}
