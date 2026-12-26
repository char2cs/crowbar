package descriptor

import "embed"

//go:embed descriptors/*.yaml descriptors/*.json
var embedded embed.FS
