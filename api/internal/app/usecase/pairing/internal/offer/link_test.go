package offer_test

import (
	"fmt"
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
			name:      "a name with what a query reads differently",
			computer:  "A+B & C=D #1 %3A é",
			addresses: []string{"10.0.0.1:3737"},
			want:      "crowbar://pair?a=10.0.0.1:3737&c=482913&f=" + digest + "&n=A%2BB%20%26%20C%3DD%20%231%20%253A%20%C3%A9",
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

type refusedCase struct {
	name      string
	addresses []string
	want      []string
}

func TestComposeMakesOnlyLinksThePhoneTakes(t *testing.T) {
	many := numbered(124)
	name := "studio-mac.local:3737"
	cases := []refusedCase{
		{name: "sixteen stay", addresses: numbered(16), want: numbered(16)},
		{name: "of very many the first and the last stay", addresses: append(numbered(124), name), want: append(many[:15:15], name)},
		{
			name: "what the phone can't read is left out",
			addresses: []string{
				"10.0.0.1:3737", "[fe80::1%en0]:3737", "büro.local:3737", "my_box.local:3737",
				"-box.local:3737", "nonsense", "[fd00::2]:3737", name,
			},
			want: []string{"10.0.0.1:3737", "[fd00::2]:3737", name},
		},
		{name: "no address is no link"},
		{name: "nothing readable is no link", addresses: []string{"büro.local:3737"}},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			assertAddresses(t, tt)
		})
	}
}

func assertAddresses(
	t *testing.T,
	tt refusedCase,
) {
	t.Helper()
	link, rows, err := offer.Compose("Studio Mac", "482913", digest, tt.addresses)
	require.NoError(t, err)
	parsed, err := url.Parse(link)
	require.NoError(t, err)

	assert.Equal(t, tt.want, parsed.Query()["a"])
	assert.Equal(t, len(tt.want) == 0, link == "")
	assert.Equal(t, len(tt.want) == 0, len(rows) == 0)
}

func numbered(
	count int,
) (
	addresses []string,
) {
	for i := range count {
		addresses = append(addresses, fmt.Sprintf("10.0.%d.1:3737", i))
	}
	return addresses
}
