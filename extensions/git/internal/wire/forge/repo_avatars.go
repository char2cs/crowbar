package forge

import (
	"encoding/base64"
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/forge"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/avatar"
)

const base64Marker = ";base64,"

type repoAvatars struct {
	forge   *forge.Forge
	avatars *avatar.Avatars
}

func (a repoAvatars) OwnerImage(repo string) (
	image []byte,
	err error,
) {
	source := a.forge.OwnerAvatarURL(repo)
	if source == "" {
		return nil, nil
	}
	dataURL, err := a.avatars.DataURLFrom(source)
	if err != nil {
		return nil, fmt.Errorf("forge: owner image: %w", err)
	}
	_, encoded, found := strings.Cut(dataURL, base64Marker)
	if !found {
		return nil, fmt.Errorf("forge: owner image: malformed data url")
	}
	image, err = base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return nil, fmt.Errorf("forge: owner image: decode: %w", err)
	}
	return image, nil
}
