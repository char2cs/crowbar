package adapter

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAdapterOpts_StoreOptions(
	t *testing.T,
) {
	tests := []struct {
		name string
		opts adapterOpts
		want int
	}{
		{name: "no hook", opts: adapterOpts{}},
		{name: "hook", opts: adapterOpts{commitHook: func(string) {}}, want: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Len(t, tt.opts.storeOptions(), tt.want)
		})
	}
}
