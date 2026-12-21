package scope

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
	witfs "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/fs"
	witthreads "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/threads"

	"github.com/stretchr/testify/require"
)

func TestFromReadsWhatWithBound(t *testing.T) {
	bound := wit.Imports{Fs: struct{ witfs.Host }{}, Threads: struct{ witthreads.Host }{}}
	tests := []struct {
		name string
		bind func() context.Context
		want wit.Imports
	}{
		{name: "bound", bind: func() context.Context { return With(context.Background(), bound) }, want: bound},
		{name: "unbound", bind: context.Background, want: wit.Imports{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := From(tt.bind())
			require.Equal(t, tt.want.Fs == nil, got.Fs == nil)
			require.Equal(t, tt.want.Threads == nil, got.Threads == nil)
		})
	}
}
