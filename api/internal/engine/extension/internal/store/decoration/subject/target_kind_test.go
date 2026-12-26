package subject_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/subject"
)

func TestTargetKind(t *testing.T) {
	tests := []struct {
		name  string
		kind  subject.TargetKind
		known bool
		class subject.Class
	}{
		{"folder", subject.TargetFolder, true, subject.ClassRow},
		{"thread", subject.TargetThread, true, subject.ClassRow},
		{"space", subject.TargetSpace, true, subject.ClassRow},
		{"file", subject.TargetFile, true, subject.ClassFile},
		{"panel", subject.TargetPanel, true, subject.ClassRow},
		{"unknown", subject.TargetKind("other"), false, subject.ClassRow},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.known, tt.kind.Known())
			assert.Equal(t, tt.class, tt.kind.Class())
		})
	}
}
