package migrate

import (
	"crypto/sha256"
)

type digests map[string][sha256.Size]byte
