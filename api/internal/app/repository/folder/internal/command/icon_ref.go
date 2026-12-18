package command

import (
	"crypto/sha256"
	"encoding/hex"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/record"
)

func IconRef(
	image []byte,
) string {
	sum := sha256.Sum256(image)
	return record.ImagePrefix + hex.EncodeToString(sum[:])
}
