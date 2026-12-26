package archive

import (
	"crypto/sha256"
)

type Digests map[string][sha256.Size]byte
