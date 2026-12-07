package manifest_test

import (
	"testing"
)

func TestValidateLimits(t *testing.T) {
	requireRejections(t, []rejection{
		{name: "memory above maximum", old: `storage-version: 1
`, replacement: `storage-version: 1
limits: { memory-mib: 257 }
`, key: "limits.memory-mib"},
		{name: "negative memory", old: `storage-version: 1
`, replacement: `storage-version: 1
limits: { memory-mib: -1 }
`, key: "limits.memory-mib"},
		{name: "cpu above maximum", old: `storage-version: 1
`, replacement: `storage-version: 1
limits: { cpu-ms: { mcp-call: 10001 } }
`, key: "limits.cpu-ms.mcp-call"},
		{name: "cpu of zero", old: `storage-version: 1
`, replacement: `storage-version: 1
limits: { cpu-ms: { mcp-call: 0 } }
`, key: "limits.cpu-ms.mcp-call"},
		{name: "cpu for migrate", old: `storage-version: 1
`, replacement: `storage-version: 1
limits: { cpu-ms: { migrate: 5000 } }
`, key: "limits.cpu-ms.migrate"},
		{name: "unknown limit", old: `storage-version: 1
`, replacement: `storage-version: 1
limits: { disk-mib: 5 }
`, key: "disk-mib"},
	})
}
