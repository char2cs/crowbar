package variant

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
	"github.com/char2cs/crowbar/api/tests/flows/client"
)

type answerLink struct {
	Link
	body string
}

func (a answerLink) Do(
	_ context.Context,
	_ binding.Request,
) (
	client.Response,
	error,
) {
	return client.Response{Status: 200, Body: []byte(a.body)}, nil
}

func TestAttemptRunChecksTheExpectations(t *testing.T) {
	tests := []struct {
		name    string
		expect  map[string]any
		wantErr error
	}{
		{name: "holds", expect: map[string]any{"state": "ready"}},
		{name: "does not hold", expect: map[string]any{"state": "other"}, wantErr: ErrUnexpected},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			next := attempt{link: answerLink{body: `{"data":{"state":"ready"}}`}, expect: tc.expect}
			response, err := next.run(context.Background())
			require.ErrorIs(t, err, tc.wantErr)
			require.Equal(t, 200, response.Status)
		})
	}
}
