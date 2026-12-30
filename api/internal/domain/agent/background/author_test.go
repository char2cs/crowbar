package background_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/agent/background"
)

func TestAuthorOrPerson(t *testing.T) {
	tests := []struct {
		name   string
		author background.Author
		want   background.Author
	}{
		{name: "nobody named is a person", want: background.AuthorPerson},
		{name: "an extension stays one", author: background.AuthorExtension, want: background.AuthorExtension},
		{name: "an agent stays one", author: background.AuthorAgent, want: background.AuthorAgent},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, tc.author.OrPerson())
		})
	}
}
