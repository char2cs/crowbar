package storm

import (
	"github.com/google/uuid"
)

type World struct {
	SpaceID  string
	ThreadID string
	SpaceDir string
	SpareDir string
}

func fresh(
	label string,
) string {
	return uuid.NewSHA1(uuid.NameSpaceURL, []byte("storm/"+label)).String()
}
