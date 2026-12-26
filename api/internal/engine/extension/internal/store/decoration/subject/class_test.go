package subject_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/quota"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/subject"
)

func TestClassRoom(t *testing.T) {
	tests := []struct {
		name  string
		class subject.Class
		used  int
		want  int
	}{
		{"row with nothing used", subject.ClassRow, 0, quota.MaxDecorationsPerKind},
		{"row with some used", subject.ClassRow, 5, quota.MaxDecorationsPerKind - 5},
		{"file with some used", subject.ClassFile, 7, quota.MaxDecorationsPerFileKind - 7},
		{"row at the limit", subject.ClassRow, quota.MaxDecorationsPerKind, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.class.Room(tt.used))
		})
	}
}
