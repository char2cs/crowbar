package wacogo

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestImportsFromReadsWhatWithImportsBound(t *testing.T) {
	bound := dispatchImports()
	tests := []struct {
		name string
		bind func() context.Context
		want Imports
	}{
		{name: "bound", bind: func() context.Context { return WithImports(context.Background(), bound) }, want: bound},
		{name: "unbound", bind: context.Background, want: Imports{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := importsFrom(tt.bind())
			require.Equal(t, tt.want.Fs == nil, got.Fs == nil)
			require.Equal(t, tt.want.Threads == nil, got.Threads == nil)
		})
	}
}
