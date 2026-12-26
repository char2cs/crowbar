package style_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/folder/style"
)

func TestStyle_Check(t *testing.T) {
	valid := []style.Style{
		{},
		{TitleFrom: style.TitleFromThread, Font: style.FontHeading},
		{TitleFrom: style.TitleFromLabel, Font: style.FontMono},
		{Icon: "image:0123abcd", Font: style.FontText},
	}
	for _, s := range valid {
		require.NoError(t, s.Check("update"))
	}

	invalid := map[string]style.Style{
		"unknown title source": {TitleFrom: "name"},
		"unknown font":         {Font: "serif"},
	}
	for name, s := range invalid {
		t.Run(name, func(t *testing.T) {
			err := s.Check("update")
			require.Error(t, err)
			assert.Contains(t, err.Error(), "update: ")
		})
	}
}
