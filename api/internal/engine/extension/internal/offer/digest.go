package offer

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

const digestLength = 16

var ErrReviewChanged = problem.New(problem.Conflict, "what this extension asks for has changed since you looked at it; look again and confirm")

func Digest(
	offered registry.Offer,
	ask registry.Ask,
	version string,
) (
	digest string,
	err error,
) {
	reviewed, err := json.Marshal(struct {
		Version string
		Ask     registry.Ask
		Adds    any
	}{version, ask, offered.Entry.Contributions})
	if err != nil {
		return "", fmt.Errorf("extension: digest of %s: %w", offered.ID, err)
	}
	sum := sha256.Sum256(reviewed)
	return hex.EncodeToString(sum[:])[:digestLength], nil
}
