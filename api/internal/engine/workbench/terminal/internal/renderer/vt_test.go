package renderer_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/renderer"
)

func TestRenderer_NewScreenSerializesItsOwnContent(t *testing.T) {
	r := renderer.New()
	scr, serializer := r.NewScreen(20, 5, 10)
	t.Cleanup(scr.Close)
	scr.Write([]byte("hello"))
	assert.Contains(t, string(serializer.Serialize(scr)), "hello")
}

func TestRenderer_EmitterDiffsAfterPriming(t *testing.T) {
	r := renderer.New()
	scr, _ := r.NewScreen(20, 5, 10)
	t.Cleanup(scr.Close)
	emitter := r.NewEmitter()
	emitter.Prime(scr)
	scr.Write([]byte("X"))
	data, needKeyframe := emitter.Emit(scr)
	require.False(t, needKeyframe)
	assert.Contains(t, string(data), "X")
}

func TestRenderer_GridBytes(t *testing.T) {
	tests := []struct {
		name string
		cols int
		rows int
		want int64
	}{
		{name: "standard", cols: 80, rows: 24, want: 80 * 24 * 32},
		{name: "empty", cols: 0, rows: 0, want: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { assert.Equal(t, tt.want, renderer.New().GridBytes(tt.cols, tt.rows)) })
	}
}
