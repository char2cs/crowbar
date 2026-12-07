package command

import (
	"crypto/sha256"
	"encoding/hex"
)

const imageIconPrefix = "image:"

func IconRef(
	image []byte,
) string {
	sum := sha256.Sum256(image)
	return imageIconPrefix + hex.EncodeToString(sum[:])
}
