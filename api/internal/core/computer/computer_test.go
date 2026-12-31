package computer_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/core/computer"
)

type nameCase struct {
	name      string
	goos      string
	shared    string
	sharedErr error
	host      string
	hostErr   error
	want      string
}

func TestName(t *testing.T) {
	boom := errors.New("boom")
	cases := []nameCase{
		{name: "mac takes the name in Sharing", goos: "darwin", shared: "Studio Mac\n", host: "studio-mac.local", want: "Studio Mac"},
		{name: "mac without that name takes the host name", goos: "darwin", sharedErr: boom, host: "studio-mac.local", want: "studio-mac"},
		{name: "mac with an empty name takes the host name", goos: "darwin", shared: " \n", host: "studio-mac.local", want: "studio-mac"},
		{name: "elsewhere the host name without .local", goos: "linux", shared: "ignored", host: "homelab.local", want: "homelab"},
		{name: "a plain host name stays", goos: "windows", host: "DESKTOP-1", want: "DESKTOP-1"},
		{name: "what cannot be seen or turns the text is left out", goos: "darwin", shared: "\u202ecaM\x1b\u2066 oidutS\u200f\n", want: "caM oidutS"},
		{name: "a host name of nothing to see is no name", goos: "linux", host: "\u202e\u2069", want: ""},
		{name: "no host name is no name", goos: "linux", hostErr: boom, want: ""},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			assertName(t, tt)
		})
	}
}

func assertName(
	t *testing.T,
	tt nameCase,
) {
	t.Helper()
	sharing := func(context.Context) (
		[]byte,
		error,
	) {
		return []byte(tt.shared), tt.sharedErr
	}
	host := func() (
		string,
		error,
	) {
		return tt.host, tt.hostErr
	}

	assert.Equal(t, tt.want, computer.Name(context.Background(), tt.goos, sharing, host))
}
