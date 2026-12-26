package link_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
	"github.com/char2cs/crowbar/api/tests/flows/client"
	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/link"
)

type recordingCaller struct {
	seen  []binding.Request
	reply client.Response
	err   error
}

func (r *recordingCaller) Do(
	_ context.Context,
	request binding.Request,
) (
	client.Response,
	error,
) {
	r.seen = append(r.seen, request)
	return r.reply, r.err
}

func TestSendCarriesTheKeyWithoutTouchingTheRequest(t *testing.T) {
	tests := []struct {
		name   string
		header http.Header
	}{
		{name: "no headers yet"},
		{name: "existing headers are kept", header: http.Header{"X-Other": []string{"1"}}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			caller := &recordingCaller{reply: client.Response{Status: 201, Body: []byte(`{}`)}}
			request := binding.Request{Method: "POST", Path: "/v1/spaces", Header: tc.header}
			response, err := link.Send(context.Background(), caller, request, "key-1")
			require.NoError(t, err)
			require.Equal(t, 201, response.Status)
			require.Equal(t, "key-1", caller.seen[0].Header.Get("Idempotency-Key"))
			require.Equal(t, tc.header.Get("X-Other"), caller.seen[0].Header.Get("X-Other"))
			require.Empty(t, request.Header.Get("Idempotency-Key"))
		})
	}
}

func TestSendNamesTheRequestWhenTheCallFails(t *testing.T) {
	boom := errors.New("down")
	caller := &recordingCaller{err: boom}
	_, err := link.Send(context.Background(), caller, binding.Request{Method: "POST", Path: "/v1/spaces"}, "key-1")
	require.ErrorIs(t, err, boom)
	require.ErrorContains(t, err, "POST /v1/spaces")
}

func TestSameAnswer(t *testing.T) {
	created := client.Response{Status: 201, Body: []byte(`{"data":{"id":"a"}}`)}
	tests := []struct {
		name   string
		second client.Response
		want   error
	}{
		{name: "identical", second: created},
		{name: "another status", second: client.Response{Status: 409, Body: created.Body}, want: link.ErrDiverged},
		{name: "another body", second: client.Response{Status: 201, Body: []byte(`{"data":{"id":"b"}}`)}, want: link.ErrDiverged},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, link.SameAnswer(created, tc.second), tc.want)
		})
	}
}
