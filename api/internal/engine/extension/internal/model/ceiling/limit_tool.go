package ceiling

import "time"

const (
	MaxToolsPerExtension = 32
	MaxToolIDLength      = 37
	MaxToolDescription   = 1 * Kib
	MaxToolSchema        = 16 * Kib
	MaxToolResult        = 1 * Mib
	MaxHermesServers     = 16
	HermesWait           = 25 * time.Second
)
