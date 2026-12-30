package computer_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/core/computer"
)

type localNameCase struct {
	name     string
	goos     string
	mac      string
	macErr   error
	avahi    string
	avahiErr error
	want     string
}

func TestLocalName(t *testing.T) {
	boom := errors.New("boom")
	cases := []localNameCase{
		{name: "mac says its local host name", goos: "darwin", mac: "Studio-Mac\n", want: "Studio-Mac.local"},
		{name: "mac that can't say has none", goos: "darwin", mac: "ignored", macErr: boom},
		{name: "mac with an empty one has none", goos: "darwin", mac: "\n"},
		{name: "linux takes the name avahi answers for", goos: "linux", avahi: "homelab.local", want: "homelab.local"},
		{name: "linux without avahi has none", goos: "linux", avahi: "ignored.local", avahiErr: boom},
		{name: "a name outside the local network is none", goos: "linux", avahi: "homelab.example.com"},
		{name: "elsewhere there is none", goos: "windows", mac: "PC", avahi: "pc.local"},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			assertLocalName(t, tt)
		})
	}
}

func assertLocalName(
	t *testing.T,
	tt localNameCase,
) {
	t.Helper()
	mac := func(context.Context) (
		[]byte,
		error,
	) {
		return []byte(tt.mac), tt.macErr
	}
	avahi := func(context.Context) (
		string,
		error,
	) {
		return tt.avahi, tt.avahiErr
	}

	assert.Equal(t, tt.want, computer.LocalName(context.Background(), tt.goos, mac, avahi))
}
