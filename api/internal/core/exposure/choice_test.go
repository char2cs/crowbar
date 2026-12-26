package exposure

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type validateCase struct {
	name    string
	address string
	wantErr string
}

func TestValidate(t *testing.T) {
	cases := []validateCase{
		{name: "exposed", address: "0.0.0.0:3737"},
		{name: "no port", address: "nonsense", wantErr: "not a host:port"},
		{name: "port zero", address: "0.0.0.0:0", wantErr: "must be a number"},
		{name: "port too large", address: "0.0.0.0:99999", wantErr: "must be a number"},
		{name: "port not numeric", address: "0.0.0.0:http", wantErr: "must be a number"},
		{name: "loopback", address: "127.0.0.1:3737", wantErr: "loopback"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assertValidate(t, tc)
		})
	}
}

func assertValidate(
	t *testing.T,
	tc validateCase,
) {
	t.Helper()
	err := validate(tc.address)
	if tc.wantErr == "" {
		require.NoError(t, err)
		return
	}
	require.ErrorContains(t, err, tc.wantErr)
}

type loadCase struct {
	name    string
	content string
	want    choice
	wantErr bool
}

func TestLoad(t *testing.T) {
	cases := []loadCase{
		{name: "missing file", want: choice{Address: DefaultAddress}},
		{name: "saved choice", content: `{"enabled":true,"address":"0.0.0.0:4000"}`, want: choice{Enabled: true, Address: "0.0.0.0:4000"}},
		{name: "empty address defaults", content: `{"enabled":true}`, want: choice{Enabled: true, Address: DefaultAddress}},
		{name: "invalid json", content: `{nope`, wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assertLoad(t, tc)
		})
	}
}

func assertLoad(
	t *testing.T,
	tc loadCase,
) {
	t.Helper()
	root := t.TempDir()
	if tc.content != "" {
		require.NoError(t, os.WriteFile(filepath.Join(root, choiceFile), []byte(tc.content), privateFileMode))
	}
	got, err := load(root)
	if tc.wantErr {
		require.Error(t, err)
		return
	}
	require.NoError(t, err)
	assert.Equal(t, tc.want, got)
}

func TestSave_RoundTrips(t *testing.T) {
	root := t.TempDir()
	want := choice{Enabled: true, Address: "0.0.0.0:4000"}
	require.NoError(t, save(root, want))
	got, err := load(root)
	require.NoError(t, err)
	assert.Equal(t, want, got)
}
