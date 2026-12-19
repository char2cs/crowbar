package target_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/capability"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/target"
	threadrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/record"
)

var _ capability.Agents = (*target.Resolver)(nil)

type recordsStub struct {
	record threadrecord.Record
	err    error
}

func (r recordsStub) Get(
	context.Context,
	string,
) (
	threadrecord.Record,
	error,
) {
	return r.record, r.err
}

type descriptorsStub map[string]*descriptor.Descriptor

func (d descriptorsStub) Get(
	_ context.Context,
	providerID string,
) (
	*descriptor.Descriptor,
	error,
) {
	found, ok := d[providerID]
	if !ok {
		return nil, descriptor.ErrUnknown
	}
	return found, nil
}

func TestResolver_Resolve(t *testing.T) {
	claude := &descriptor.Descriptor{ID: "claude"}
	missing := errors.New("no such thread")
	tests := []struct {
		name     string
		records  recordsStub
		provider string
		want     target.Target
		wantErr  error
	}{
		{
			name:     "the thread's directory and the provider's descriptor",
			records:  recordsStub{record: threadrecord.Record{Cwd: "/work/a"}},
			provider: "claude",
			want:     target.Target{Descriptor: claude, Cwd: "/work/a"},
		},
		{name: "unknown thread", records: recordsStub{err: missing}, provider: "claude", wantErr: missing},
		{name: "unknown provider", records: recordsStub{}, provider: "nope", wantErr: descriptor.ErrUnknown},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			targets := target.NewResolver(tc.records, descriptorsStub{"claude": claude})

			got, err := targets.Resolve(t.Context(), "t1", tc.provider)

			require.ErrorIs(t, err, tc.wantErr)
			assert.Equal(t, tc.want, got)
		})
	}
}
