package request_test

import (
	"testing"

	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/request"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

func TestItemID(t *testing.T) {
	assert.Equal(t, "git/git.new-thread", request.ItemID(request.Footer{Ext: "git", Submit: "git.new-thread"}))
}

func TestOthers(t *testing.T) {
	declared := []extension.ID{"git", "docs"}
	footer := []request.Footer{{Ext: "docs"}, {Ext: "lint"}, {Ext: "git"}}

	got := request.Others(declared, footer, "git")

	assert.Equal(t, []extension.ID{"docs", "lint"}, got)
}

func TestSetupFailed(t *testing.T) {
	tests := []struct {
		name  string
		items []domainoperation.Item
		want  bool
	}{
		{"a failed folder setup", []domainoperation.Item{request.SetupItem(domainoperation.Failed)}, true},
		{"a setup that held", []domainoperation.Item{request.SetupItem(domainoperation.Succeeded)}, false},
		{"another failed item", []domainoperation.Item{{ID: "git/git.new-thread", State: domainoperation.Failed}}, false},
		{"no items", nil, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, request.SetupFailed(domainoperation.Operation{Items: tc.items}))
		})
	}
}
