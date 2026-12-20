package spy

import (
	"github.com/char2cs/crowbar/api/internal/app/usecase/extension"
)

func NewRig(
	life *FakeLife,
) extension.Usecase {
	return extension.New(life, life, life, FakeReads{})
}
