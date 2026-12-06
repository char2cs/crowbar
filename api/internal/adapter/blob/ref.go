package blob

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
)

const RefPrefix = "sha256:"

func ValidRef(
	ref string,
) bool {
	digest, ok := strings.CutPrefix(ref, RefPrefix)
	return ok && len(digest) == sha256.Size*2 && isHex(digest)
}

func refOf(
	payload []byte,
) string {
	sum := sha256.Sum256(payload)
	return RefPrefix + hex.EncodeToString(sum[:])
}

func isHex(
	s string,
) bool {
	for _, r := range s {
		switch {
		case r >= '0' && r <= '9', r >= 'a' && r <= 'f':
		default:
			return false
		}
	}
	return true
}
