package keep_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/job/internal/keep"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/work"
)

func writeAll(
	kept keep.Kept,
	pieces []string,
) (
	last error,
) {
	for _, piece := range pieces {
		_, last = kept.Output().Write([]byte(piece))
	}
	return last
}

func TestCapped_RefusesWhatGoesOverTheLimit(t *testing.T) {
	tests := []struct {
		name   string
		pieces []string
		kept   string
		full   bool
	}{
		{"exactly the limit", []string{"1234", "5678"}, "12345678", false},
		{"one write too long", []string{"123456789"}, "12345678", true},
		{"a byte after the limit", []string{"12345678", "9"}, "12345678", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			shelf := shelved(t)
			kept := opened(t, shelf, "k")

			last := writeAll(kept, tt.pieces)

			assert.Equal(t, tt.full, last != nil)
			assert.Equal(t, tt.full, errors.Is(last, keep.ErrFull))
			assert.Equal(t, tt.kept, content(t, shelf, "k", work.Output))
		})
	}
}
