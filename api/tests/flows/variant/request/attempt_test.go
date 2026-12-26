package request

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
	"github.com/char2cs/crowbar/api/tests/flows/client"
	"github.com/char2cs/crowbar/api/tests/flows/variant/endpoint"
	"github.com/char2cs/crowbar/api/tests/flows/variant/ledger"
)

type answerLink struct {
	endpoint.Link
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
		{name: "does not hold", expect: map[string]any{"state": "other"}, wantErr: ledger.ErrUnexpected},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			next := attempt{Link: answerLink{body: `{"data":{"state":"ready"}}`}, expect: tc.expect}
			response, err := next.run(context.Background())
			require.ErrorIs(t, err, tc.wantErr)
			require.Equal(t, 200, response.Status)
		})
	}
}

func TestAttemptRunEndsAFailureWithTheResponseBody(t *testing.T) {
	long := `{"data":{"state":"ready","pad":"` + strings.Repeat("x", 3000) + `"}}`
	tests := []struct {
		name string
		body string
		want string
	}{
		{name: "a short body whole", body: `{"error":"prompt: busy"}`, want: `: response body {"error":"prompt: busy"}`},
		{name: "a long body cut at 2000 bytes", body: long, want: ": response body " + long[:2000]},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			next := attempt{Link: answerLink{body: tc.body}, expect: map[string]any{"status": 409}}

			_, err := next.run(context.Background())

			require.ErrorIs(t, err, ledger.ErrUnexpected)
			require.True(t, strings.HasSuffix(err.Error(), tc.want), err.Error())
		})
	}
}
