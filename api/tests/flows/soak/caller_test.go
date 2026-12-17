package soak_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
	"github.com/char2cs/crowbar/api/tests/flows/client"
	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/soak"
)

type scriptedTransport struct {
	resolveErr error
	doErr      error
	status     int
	resolved   []string
}

func (s *scriptedTransport) Resolve(
	_ engine.APIVersion,
	action string,
	_ map[string]any,
) (
	binding.Request,
	error,
) {
	s.resolved = append(s.resolved, action)
	return binding.Request{Method: http.MethodGet, Path: "/" + action}, s.resolveErr
}

func (s *scriptedTransport) Do(
	context.Context,
	binding.Request,
) (
	client.Response,
	error,
) {
	return client.Response{Status: s.status, Body: []byte(`{"data":{}}`)}, s.doErr
}

func TestBoundCall(t *testing.T) {
	boom := errors.New("boom")
	tests := []struct {
		name      string
		transport *scriptedTransport
		want      error
	}{
		{name: "accepted", transport: &scriptedTransport{status: http.StatusCreated}},
		{name: "refused", transport: &scriptedTransport{status: http.StatusConflict}, want: soak.ErrRefused},
		{name: "unresolvable", transport: &scriptedTransport{status: http.StatusOK, resolveErr: boom}, want: boom},
		{name: "transport down", transport: &scriptedTransport{status: http.StatusOK, doErr: boom}, want: boom},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := soak.Bound{Transport: tt.transport}.Call(t.Context(), "home.thread.get", nil)

			if tt.want == nil {
				require.NoError(t, err)
			} else {
				require.ErrorIs(t, err, tt.want)
			}
			assert.Equal(t, []string{"home.thread.get"}, tt.transport.resolved)
		})
	}
}
