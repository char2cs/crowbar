package open_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/open"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest"
)

func TestFrom(t *testing.T) {
	tests := []struct {
		name     string
		declared *manifest.Opens
		want     *open.Contribution
	}{
		{"nothing declared", nil, nil},
		{"every target", &manifest.Opens{Modal: "m", OnClose: "c", When: "work-at-risk", IDETab: "t", Sidebar: "s"}, &open.Contribution{Modal: "m", OnClose: "c", When: "work-at-risk", IDETab: "t", Sidebar: "s"}},
		{"new thread", &manifest.Opens{NewThread: &manifest.NewThreadOpen{Mode: "import"}}, &open.Contribution{NewThread: &open.NewThread{Mode: "import"}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, open.From(tt.declared))
		})
	}
}
