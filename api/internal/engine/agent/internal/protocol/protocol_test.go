package protocol_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/jsonrpcwire"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
)

func TestCheckVersion(t *testing.T) {
	ranged := &descriptor.Descriptor{ID: "p", ProtocolVersion: &descriptor.VersionRange{Min: "1.2", Max: "1.9"}}
	minOnly := &descriptor.Descriptor{ID: "p", ProtocolVersion: &descriptor.VersionRange{Min: "2"}}
	maxOnly := &descriptor.Descriptor{ID: "p", ProtocolVersion: &descriptor.VersionRange{Max: "2.0.1"}}
	cases := []struct {
		name    string
		d       *descriptor.Descriptor
		actual  string
		wantErr bool
	}{
		{name: "no declared range accepts anything", d: &descriptor.Descriptor{}, actual: "9.9"},
		{name: "an unknown actual version is accepted", d: ranged, actual: ""},
		{name: "inside the range", d: ranged, actual: "1.5"},
		{name: "at the lower bound", d: ranged, actual: "1.2"},
		{name: "at the upper bound", d: ranged, actual: "1.9.0"},
		{name: "below the minimum", d: ranged, actual: "1.1.9", wantErr: true},
		{name: "above the maximum", d: ranged, actual: "2.0", wantErr: true},
		{name: "numeric not lexical comparison", d: ranged, actual: "1.10", wantErr: true},
		{name: "minimum only, below", d: minOnly, actual: "1.9", wantErr: true},
		{name: "minimum only, above", d: minOnly, actual: "10"},
		{name: "maximum only, above", d: maxOnly, actual: "2.0.2", wantErr: true},
		{name: "maximum only, below", d: maxOnly, actual: "2.0.0"},
		{name: "a non numeric component counts as zero", d: ranged, actual: "1.x", wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := protocol.CheckVersion(tc.d, tc.actual)

			assert.Equal(t, tc.wantErr, err != nil)
		})
	}
}

func TestCheckVersion_NamesTheProviderAndTheRange(t *testing.T) {
	d := &descriptor.Descriptor{ID: "codex", ProtocolVersion: &descriptor.VersionRange{Min: "1.0", Max: "1.9"}}

	err := protocol.CheckVersion(d, "2.0")

	assert.EqualError(t, err, "protocol: codex: provider protocol 2.0 is outside the supported range [1.0, 1.9]")
}

func TestAPIFailureReason(t *testing.T) {
	cases := []struct {
		name       string
		err        error
		wantReason string
		wantOK     bool
	}{
		{
			name:       "the provider's refusal through any wrapping",
			err:        fmt.Errorf("turn: %w", &jsonrpcwire.JSONRPCCallError{Method: "turn/start", Message: "rate limited"}),
			wantReason: "rate limited",
			wantOK:     true,
		},
		{
			name:       "the detail follows the message",
			err:        &jsonrpcwire.JSONRPCCallError{Method: "turn/start", Message: "invalid params", Detail: "field model"},
			wantReason: "invalid params: field model",
			wantOK:     true,
		},
		{name: "a transport failure is not the provider's refusal", err: errors.New("connection reset")},
		{name: "nil is not a refusal"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			reason, ok := protocol.APIFailureReason(tc.err)

			assert.Equal(t, tc.wantOK, ok)
			assert.Equal(t, tc.wantReason, reason)
		})
	}
}
