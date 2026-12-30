package seal_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/seal"
)

func TestBook(
	t *testing.T,
) {
	tests := []struct {
		name string
		do   func(seal.Book)
		want bool
	}{
		{"nobody sealed it", func(seal.Book) {}, false},
		{"sealed", func(s seal.Book) { s.Seal("c") }, true},
		{"another chat sealed", func(s seal.Book) { s.Seal("other") }, false},
		{"unsealed again", func(s seal.Book) { s.Seal("c"); s.Unseal("c") }, false},
		{"unsealing one never sealed", func(s seal.Book) { s.Unseal("c") }, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			seals := seal.NewBook()

			tc.do(seals)

			assert.Equal(t, tc.want, seals.Sealed("c"))
		})
	}
}
