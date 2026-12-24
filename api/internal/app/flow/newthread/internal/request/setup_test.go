package request_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/request"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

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
