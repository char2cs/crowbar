package payload

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func idsOf(
	tasks []Payload,
) (
	ids []string,
) {
	for _, task := range tasks {
		id, _ := task["id"].(string)
		ids = append(ids, id)
	}
	return ids
}

func TestBackground(t *testing.T) {
	tests := []struct {
		name string
		do   func(*Background)
		want []string
	}{
		{name: "empty", do: func(*Background) {}},
		{name: "start", do: func(b *Background) { b.Start("a", "shell", "sleep", nil) }, want: []string{"a"}},
		{
			name: "finish removes only the named task",
			do: func(b *Background) {
				b.Start("a", "shell", "sleep", nil)
				b.Start("b", "monitor", "watch", Payload{"command": "tail"})
				b.Finish("a")
			},
			want: []string{"b"},
		},
		{name: "finish unknown", do: func(b *Background) { b.Start("a", "shell", "x", nil); b.Finish("z") }, want: []string{"a"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var background Background
			tc.do(&background)
			require.Equal(t, tc.want, idsOf(background.Running()))
		})
	}
}

func TestBackgroundRunningIsASnapshot(t *testing.T) {
	var background Background
	background.Start("a", "shell", "x", nil)
	snapshot := background.Running()
	background.Finish("a")
	require.Len(t, snapshot, 1)
	require.Empty(t, background.Running())
}
