package model

const (
	MaxDecorationsPerKind     = 2000
	MaxDecorationsPerFileKind = 2000
	MaxDecorationBytes        = 4 * kib

	MaxIgnorePatternsPerFolder = 1000
	MaxIgnorePatternBytes      = 1 * kib
	MaxIgnorePatternsBytes     = 64 * kib

	MaxOwnedFolders = 10000
	MaxFolderStyle  = 1 * kib
	MaxFolderIcon   = 2 * mib
	MaxStorageBytes = 64 * mib
	MaxPackageBytes = 32 * mib
	WarmWebviews    = 2
)
