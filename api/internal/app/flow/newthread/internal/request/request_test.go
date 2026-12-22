package request_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/request"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/operation/call"
)

func TestOf(t *testing.T) {
	tests := []struct {
		name    string
		action  *call.Action
		want    request.Request
		wantErr bool
	}{
		{
			name:   "a stored intent carries the operation's id and space",
			action: &call.Action{Values: []byte(`{"folder":"repo"}`)},
			want:   request.Request{ID: "thread-1", Space: "space-1", Folder: "repo"},
		},
		{name: "no intent is refused", wantErr: true},
		{name: "an unreadable intent is refused", action: &call.Action{Values: []byte(`[`)}, wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := request.Of(domainoperation.Operation{ID: "thread-1", Space: "space-1", Action: tc.action})

			require.Equal(t, tc.wantErr, err != nil)
			assert.Equal(t, tc.want, got)
		})
	}
}
