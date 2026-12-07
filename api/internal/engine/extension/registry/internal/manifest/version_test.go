package manifest_test

import (
	"testing"
)

func TestVersionRules(t *testing.T) {
	requireRejections(t, []rejection{
		{name: "version with sign", old: "version: 1.0.0", replacement: "version: 1.+1.0", key: "version"},
		{name: "version with four parts", old: "version: 1.0.0", replacement: "version: 1.0.0.0", key: "version"},
		{name: "world version with three dots", old: "world: crowbar:extension/extension@1.0.0", replacement: "world: crowbar:extension/extension@1.0.0.0", key: "world"},
		{name: "world version with empty part", old: "world: crowbar:extension/extension@1.0.0", replacement: "world: crowbar:extension/extension@1..0", key: "world"},
	})
}
