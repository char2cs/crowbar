package conform

import "crypto/sha256"

type gateEntry struct {
	digest [sha256.Size]byte
	report Report
}
