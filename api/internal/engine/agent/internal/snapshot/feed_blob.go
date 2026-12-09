package snapshot

import (
	"context"
	"crypto/sha256"
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

const (
	blobRefPrefix = "sha256:"
	blobDigestLen = sha256.Size * 2
)

func (f *Feed) Blob(
	ctx context.Context,
	threadID string,
	ref string,
) (
	[]byte,
	error,
) {
	if !validBlobRef(ref) {
		return nil, fmt.Errorf("blob: %q: %w", ref, transcript.ErrProblemInvalidArgument)
	}
	if err := f.known(ctx, "blob", threadID); err != nil {
		return nil, err
	}
	data, err := f.blobs.Get(ref)
	if err != nil {
		return nil, fmt.Errorf("blob: %s: %w", ref, err)
	}
	return data, nil
}

func validBlobRef(
	ref string,
) bool {
	digest, ok := strings.CutPrefix(ref, blobRefPrefix)
	return ok && len(digest) == blobDigestLen && isLowerHex(digest)
}

func isLowerHex(
	s string,
) bool {
	for _, r := range s {
		isDigit := r >= '0' && r <= '9'
		isLowerLetter := r >= 'a' && r <= 'f'
		if !isDigit && !isLowerLetter {
			return false
		}
	}
	return true
}
