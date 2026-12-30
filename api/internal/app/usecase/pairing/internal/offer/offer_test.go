package offer_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/usecase/pairing/internal/offer"
)

const digest = "7c1e94ab00112233445566778899aabbccddeeff00112233445566778899aabb"

func TestComposePicturesTheLinkItAnswers(t *testing.T) {
	cases := []struct {
		name      string
		addresses []string
	}{
		{name: "no address"},
		{name: "one address", addresses: []string{"192.168.1.20:3737"}},
		{name: "many addresses", addresses: []string{
			"studio-mac.local:3737", "100.64.0.7:3737", "10.0.0.1:3737", "172.17.0.1:3737",
			"172.18.0.1:3737", "172.19.0.1:3737", "192.168.100.200:3737", "[fd00::1]:3737",
		}},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			link, rows, err := offer.Compose("Studio Mac", "482913", digest, tt.addresses)

			require.NoError(t, err)
			assert.Equal(t, link, scanned(t, rows))
		})
	}
}

func TestComposeRefusesWhatNoPictureHolds(t *testing.T) {
	_, rows, err := offer.Compose(strings.Repeat("n", 4000), "482913", digest, nil)

	require.ErrorContains(t, err, "offer:")
	assert.Empty(t, rows)
}
