package assemblefix

import (
	"os"
)

type SelfBinPath struct{}

func (SelfBinPath) Resolve(
	_ string,
) string {
	return os.Args[0]
}
