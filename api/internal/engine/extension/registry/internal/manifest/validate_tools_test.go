package manifest_test

import (
	"testing"
)

func TestValidateTools(t *testing.T) {
	requireRejections(t, []rejection{
		{name: "tool name with dash", old: "name: branch_out", replacement: "name: branch-out", key: "contributes.tools[0].name"},
		{name: "tool name too long", old: "name: branch_out", replacement: "name: aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", key: "contributes.tools[0].name"},
		{name: "tool without description", old: `      description: "Reply to an existing review thread. Get thread ids from list_review_threads."`, replacement: `      description: ""`, key: "contributes.tools[3].description"},
		{name: "tool description over one kibibyte", old: `      description: "Reply to an existing review thread. Get thread ids from list_review_threads."`, replacement: `      description: "xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx"`, key: "contributes.tools[3].description"},
		{name: "tool schema outside tools", old: "schema: tools/branch_out.schema.json", replacement: "schema: events/review-changed.schema.json", key: "contributes.tools[0].schema"},
		{name: "tool schema not listed", old: "schema: tools/branch_out.schema.json", replacement: "schema: tools/missing.schema.json", key: "contributes.tools[0].schema"},
		{name: "tool repeated", old: "name: set_branch_name", replacement: "name: branch_out", key: "contributes.tools"},
	})
}
