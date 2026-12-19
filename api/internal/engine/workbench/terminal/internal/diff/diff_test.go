package diff

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNew(t *testing.T) {
	tests := []struct {
		name         string
		prime        bool
		wantKeyframe bool
	}{
		{name: "an unprimed emitter demands a keyframe", prime: false, wantKeyframe: true},
		{name: "a primed emitter streams a diff", prime: true, wantKeyframe: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m, _ := newTestModel(t, 10, 3)
			e := New()
			if tt.prime {
				e.Prime(m)
			}
			m.Write([]byte("x"))

			data, need := e.Emit(m)

			require.Equal(t, tt.wantKeyframe, need)
			if tt.prime {
				assert.Contains(t, string(data), "x")
			}
		})
	}
}
