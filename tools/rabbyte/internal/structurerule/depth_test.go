package structurerule_test

import (
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/structurerule"
)

func TestJudgeInternalDepth(t *testing.T) {
	tests := []struct {
		name string
		dir  string
		want string
	}{
		{name: "three", dir: "internal/a/internal/b/internal/c"},
		{name: "four", dir: "internal/a/internal/b/internal/c/internal/d", want: "internal levels"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertMessages(t, structurerule.Judge(".", []string{tt.dir}), tt.want)
		})
	}
}
