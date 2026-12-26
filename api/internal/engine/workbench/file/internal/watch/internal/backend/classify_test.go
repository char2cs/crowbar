package backend_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/filechange"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/internal/backend"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/internal/stream"
)

func TestClassify(t *testing.T) {
	tests := []struct {
		name string
		op   stream.Op
		want filechange.Type
	}{
		{name: "create wins over write", op: stream.OpCreate | stream.OpWrite, want: filechange.Created},
		{name: "remove", op: stream.OpRemove, want: filechange.Deleted},
		{name: "rename", op: stream.OpRename, want: filechange.Renamed},
		{name: "write", op: stream.OpWrite, want: filechange.Modified},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, backend.Classify(tt.op))
		})
	}
}
