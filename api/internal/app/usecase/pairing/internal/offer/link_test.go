package offer_test

import (
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/usecase/pairing/internal/offer"
)

type linkCase struct {
	name      string
	computer  string
	addresses []string
	want      string
}

func TestLink(t *testing.T) {
	cases := []linkCase{
		{
			name:      "addresses in their order and a name with a space",
			computer:  "Studio Mac",
			addresses: []string{"studio-mac.local:3737", "100.64.0.7:3737"},
			want: "crowbar://pair?a=studio-mac.local:3737&a=100.64.0.7:3737&c=482913&f=" +
				digest + "&n=Studio%20Mac",
		},
		{
			name:     "a name with what a query reads differently",
			computer: "A+B & C=D #1 %3A é",
			want:     "crowbar://pair?c=482913&f=" + digest + "&n=A%2BB%20%26%20C%3DD%20%231%20%253A%20%C3%A9",
		},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			assertLink(t, tt)
		})
	}
}

func assertLink(
	t *testing.T,
	tt linkCase,
) {
	t.Helper()
	link, _, err := offer.Compose(tt.computer, "482913", digest, tt.addresses)
	require.NoError(t, err)
	assert.Equal(t, tt.want, link)

	parsed, err := url.Parse(link)
	require.NoError(t, err)
	query := parsed.Query()
	assert.Equal(t, tt.computer, query.Get("n"))
	assert.Equal(t, tt.addresses, query["a"])
}
