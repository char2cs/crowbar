package bundle

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
)

const (
	manifestName     = "crowbar.extension.yaml"
	uiDir            = "ui"
	incomingDir      = "incoming"
	pointerName      = ".current"
	partialPrefix    = ".unpack-"
	tempPrefix       = ".tmp-"
	tempPattern      = tempPrefix + "*"
	dirMode          = 0o700
	fileMode         = 0o600
	packageKey       = "package"
	unpackedMultiple = 4
	maxUnpackedBytes = unpackedMultiple * ceiling.MaxPackageBytes
)
