package manifest_test

import (
	"testing"
)

func TestDuplicates(t *testing.T) {
	requireRejections(t, []rejection{
		{name: "repeated host", old: "net: [avatars.githubusercontent.com]", replacement: "net: [a.example.com, a.example.com]", key: "grants.net"},
		{name: "repeated schedule id", old: "{ id: origin-sync,", replacement: "{ id: forge-poll,", key: "schedule"},
		{name: "repeated tool", old: "name: get_review_scope", replacement: "name: branch_out", key: "contributes.tools"},
	})
}
