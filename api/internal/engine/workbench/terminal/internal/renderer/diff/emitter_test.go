package diff

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen"
)

func leaveUnprimed(
	_ Emitter,
	_ screen.Screen,
) {
}

func primeEmitter(
	e Emitter,
	m screen.Screen,
) {
	e.Prime(m)
}

func TestNew(t *testing.T) {
	tests := []struct {
		name         string
		prime        func(e Emitter, m screen.Screen)
		wantKeyframe bool
		wantData     string
	}{
		{
			name:         "an unprimed emitter demands a keyframe",
			prime:        leaveUnprimed,
			wantKeyframe: true,
		},
		{
			name:     "a primed emitter streams a diff",
			prime:    primeEmitter,
			wantData: "x",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m, _ := newTestModel(t, 10, 3)
			e := New()
			tt.prime(e, m)
			m.Write([]byte("x"))

			data, need := e.Emit(m)

			require.Equal(t, tt.wantKeyframe, need)
			assert.Contains(t, string(data), tt.wantData)
		})
	}
}
