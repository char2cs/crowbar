package bundle_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/extension/bundle"
)

func TestHolds(
	t *testing.T,
) {
	members := bundle.Bundle{{ID: "git"}, {ID: "lantern"}}
	tests := []struct {
		name   string
		bundle bundle.Bundle
		id     extension.ID
		want   bool
	}{
		{name: "the first member", bundle: members, id: "git", want: true},
		{name: "a later member", bundle: members, id: "lantern", want: true},
		{name: "another extension", bundle: members, id: "demo"},
		{name: "a build that carries none", id: "git"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(
			t *testing.T,
		) {
			assert.Equal(t, tt.want, tt.bundle.Holds(tt.id))
		})
	}
}

func TestOnFromStart(
	t *testing.T,
) {
	members := bundle.Bundle{{ID: "git", OnAtStart: true}, {ID: "lantern"}}
	tests := []struct {
		name string
		id   extension.ID
		want bool
	}{
		{name: "one that is", id: "git", want: true},
		{name: "one that is off", id: "lantern"},
		{name: "one not carried", id: "demo"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(
			t *testing.T,
		) {
			assert.Equal(t, tt.want, members.OnFromStart(tt.id))
		})
	}
}
