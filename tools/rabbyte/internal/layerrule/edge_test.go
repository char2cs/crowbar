package layerrule_test

import (
	"strings"
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/layerrule"
)

func TestEdge(t *testing.T) {
	const stages = "internal/engine/agent/internal/"
	tests := []struct {
		name string
		from string
		to   string
		want string
	}{
		{name: "adapter imports a domain package", from: "internal/adapter/store", to: "internal/domain/space"},
		{name: "core imports an adapter", from: "internal/core/config", to: "internal/adapter/store", want: "core imports domain and core only"},
		{name: "stage imports a sibling stage", from: stages + "thread", to: stages + "spawn", want: "agent stage thread may import only"},
		{name: "stage imports a port sub-package", from: stages + "thread", to: "internal/engine/agent/port/lifecycle"},
		{name: "import outside internal is not judged", from: "internal/core/config", to: "cmd/crowbar"},
		{name: "parent imports its own child", from: "internal/engine/agent", to: stages + "thread"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertEdge(t, layerrule.Edge(tt.from, tt.to), tt.want)
		})
	}
}

func assertEdge(
	t *testing.T,
	got string,
	want string,
) {
	t.Helper()
	if want == "" && got != "" {
		t.Errorf("got %q want no violation", got)
	}
	if !strings.Contains(got, want) {
		t.Errorf("got %q want it to contain %q", got, want)
	}
}
