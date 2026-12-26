//go:build darwin && cgo

package fsevent

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestInodeIsOldDirectory(t *testing.T) {
	tests := []struct {
		name  string
		inode inode
		flags uint32
		want  bool
	}{
		{name: "a folder made before the watch", inode: inode{dir: true}, flags: flagCreated, want: true},
		{name: "a folder whose content must be read again", inode: inode{dir: true}, flags: flagCreated | flagRescan},
		{name: "a folder without a creation", inode: inode{dir: true}},
		{name: "a file made before the watch", flags: flagCreated},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.inode.isOldDirectory(tt.flags))
		})
	}
}
