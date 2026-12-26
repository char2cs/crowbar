package operationview_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/model/operationview"
	"github.com/char2cs/crowbar/api/internal/domain/operation"
)

func TestOperationProgressViewOf(t *testing.T) {
	none := uint8(0)
	tests := []struct {
		name   string
		source operation.Progress
		want   *operationview.ProgressView
	}{
		{"zero", operation.Progress{}, nil},
		{"zero percent", operation.Progress{Percent: &none}, &operationview.ProgressView{Percent: &none}},
		{"text", operation.Progress{Text: "waiting"}, &operationview.ProgressView{Text: "waiting"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, operationview.ProgressViewOf(tc.source))
		})
	}
}
