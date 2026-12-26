package archive_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/archive"
)

func TestRejected(t *testing.T) {
	tests := []struct {
		name   string
		reject error
		want   string
	}{
		{name: "plain reason", reject: archive.Reject("a.txt", "bad"), want: "a.txt: bad"},
		{name: "formatted reason", reject: archive.Rejectf("a.txt", "over %d", 3), want: "a.txt: over 3"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.ErrorIs(t, tt.reject, archive.ErrRejected)
			assert.Contains(t, tt.reject.Error(), tt.want)
			said := problem.Of(fmt.Errorf("extension: install: %w", tt.reject)).Message
			assert.Equal(t, "This is a bad package and was not installed. "+tt.want+".", said)
		})
	}
}
