package request_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/request"
)

const requestID = "11111111-1111-4111-8111-111111111111"

func TestNormalise(t *testing.T) {
	cases := []struct {
		name      string
		text      string
		requestID string
		want      string
		wantErr   error
	}{
		{name: "empty text", text: "", requestID: requestID, wantErr: problem.ErrInvalidArgument},
		{name: "blank text", text: " \n\t", requestID: requestID, wantErr: problem.ErrInvalidArgument},
		{name: "oversized text", text: strings.Repeat("a", 64*1024+1), requestID: requestID, wantErr: problem.ErrInvalidArgument},
		{name: "a NUL byte", text: "a\x00b", requestID: requestID, wantErr: problem.ErrInvalidArgument},
		{name: "a request id that is not a UUID", text: "hello", requestID: "not-a-uuid", wantErr: problem.ErrInvalidArgument},
		{name: "a missing request id", text: "hello", requestID: "", wantErr: problem.ErrInvalidArgument},
		{name: "the largest text", text: strings.Repeat("a", 64*1024), requestID: requestID, want: requestID},
		{name: "an upper-case request id is lowered", text: "hello", requestID: strings.ToUpper(requestID), want: requestID},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := request.Normalise(tc.text, tc.requestID)

			require.ErrorIs(t, err, tc.wantErr)
			assert.Equal(t, tc.want, got)
		})
	}
}
