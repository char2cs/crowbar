package command_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command"
)

func TestIconRef_IsTheSha256OfTheImage(t *testing.T) {
	tests := []struct {
		name  string
		image string
		want  string
	}{
		{"empty", "", "image:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"},
		{"abc", "abc", "image:ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, command.IconRef([]byte(tc.image)))
		})
	}
}
