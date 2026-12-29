package fake

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestComposerAnnounces(t *testing.T) {
	named, always := "take messages", ""
	tests := []struct {
		name     string
		composer *Composer
		want     bool
	}{
		{name: "no composer"},
		{name: "a composer that never does", composer: &Composer{}},
		{name: "a prompt it is told to", composer: &Composer{AnnouncesOn: &named}, want: true},
		{name: "every prompt", composer: &Composer{AnnouncesOn: &always}, want: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, tc.composer.Announces("take messages please"))
		})
	}
	require.False(t, (&Composer{AnnouncesOn: &named}).Announces("hello"))
}
