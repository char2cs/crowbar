package apistate_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/apiclient/apistate/frame"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/apiframe"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/apiclient/apistate"

	"github.com/stretchr/testify/assert"
)

func TestMemoryOutbound(t *testing.T) {
	tests := []struct {
		name         string
		remember     func(apistate.Memory)
		values       map[string]string
		wantKey      string
		wantValue    string
		wantLiterals int
	}{
		{
			name:      "remembered value reaches the outbound set",
			remember:  func(m apistate.Memory) { m.Store("thread", "t-1") },
			wantKey:   "thread",
			wantValue: "t-1",
		},
		{
			name:         "a literal capture stays literal",
			remember:     func(m apistate.Memory) { m.StoreLiteral("thread", "t-1") },
			wantKey:      "thread",
			wantValue:    "t-1",
			wantLiterals: 1,
		},
		{
			name:      "explicit values win and drop the literal mark",
			remember:  func(m apistate.Memory) { m.StoreLiteral("thread", "t-1") },
			values:    map[string]string{"thread": "t-2"},
			wantKey:   "thread",
			wantValue: "t-2",
		},
		{
			name:      "frame values are namespaced",
			remember:  func(m apistate.Memory) { m.StoreFrame("turn", apiframe.FrameValue{Text: "tn-1"}) },
			wantKey:   "captured.turn",
			wantValue: "tn-1",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			mem := apistate.NewMemory()
			tc.remember(mem)

			merged, literals := mem.Outbound(tc.values)

			assert.Equal(t, tc.wantValue, merged[tc.wantKey])
			assert.NotEmpty(t, merged[frame.CallIDKey])
			assert.Len(t, literals, tc.wantLiterals)
		})
	}
}

func TestMemoryCaptured(t *testing.T) {
	mem := apistate.NewMemory()
	assert.Nil(t, mem.Captured())

	mem.StoreFrame("turn", apiframe.FrameValue{Text: "tn-1"})

	assert.Equal(t, map[string]any{"captured": map[string]string{"turn": "tn-1"}}, mem.Captured())
}

func TestMemoryInject(t *testing.T) {
	mem := apistate.NewMemory()
	mem.StoreLiteral("a", "1")

	merged, literals := mem.Inject(map[string]string{"b": "2"})

	assert.Equal(t, "1", merged["a"])
	assert.Equal(t, "2", merged["b"])
	assert.Len(t, literals, 1)
	assert.Equal(t, literals, mem.Literals())
}
