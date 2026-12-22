package quota

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
)

const (
	MaxDecorationsPerKind     = 2000
	MaxDecorationsPerFileKind = 2000
	MaxDecorationBytes        = 4 * ceiling.Kib

	MaxIgnorePatternsPerFolder = 1000
	MaxIgnorePatternBytes      = 1 * ceiling.Kib
	MaxIgnorePatternsBytes     = 64 * ceiling.Kib

	MaxOwnedFolders = 10000
	MaxFolderStyle  = 1 * ceiling.Kib
	MaxFolderIcon   = 2 * ceiling.Mib
	MaxStorageBytes = 64 * ceiling.Mib
	MaxPackageBytes = 32 * ceiling.Mib
	WarmWebviews    = 2
)
