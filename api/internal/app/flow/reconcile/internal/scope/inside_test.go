package scope_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile/internal/scope"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

func TestInside(t *testing.T) {
	tests := []struct {
		name      string
		root      domainoperation.Operation
		candidate domainoperation.Operation
		want      bool
	}{
		{name: "another space is outside", root: domainoperation.Operation{Space: "s1"}, candidate: domainoperation.Operation{Space: "s2"}},
		{name: "a space operation holds its space", root: domainoperation.Operation{Space: "s1"}, candidate: domainoperation.Operation{Space: "s1"}, want: true},
		{name: "a folder below is inside", root: domainoperation.Operation{Space: "s1", Folder: "top"}, candidate: domainoperation.Operation{Space: "s1", Folder: "leaf"}, want: true},
		{name: "a folder above is outside", root: domainoperation.Operation{Space: "s1", Folder: "leaf"}, candidate: domainoperation.Operation{Space: "s1", Folder: "top"}},
		{name: "an unknown folder is outside", root: domainoperation.Operation{Space: "s1", Folder: "top"}, candidate: domainoperation.Operation{Space: "s1", Folder: "gone"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, scope.Inside(nested(t), tc.root, tc.candidate))
		})
	}
}
