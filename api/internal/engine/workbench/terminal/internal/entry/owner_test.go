package entry

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestOwner_Key(t *testing.T) {
	tests := []struct {
		name  string
		owner Owner
		want  string
	}{
		{name: "a thread wins over its space", owner: Owner{SpaceID: "space", ThreadID: "thread"}, want: "thread"},
		{name: "a space-only owner keys by space", owner: Owner{SpaceID: "space"}, want: "space"},
		{name: "an empty owner has no key", owner: Owner{}, want: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { assert.Equal(t, tt.want, tt.owner.Key()) })
	}
}
