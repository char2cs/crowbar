package client_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/client"
)

const printedCode = `echo
echo "Pairing code    ABCD-1234"
echo "Address         192.0.2.1:3737"
echo "Fingerprint     ff"
`

func TestMintCode(t *testing.T) {
	tests := []struct {
		name    string
		script  string
		want    string
		wantErr error
	}{
		{name: "code printed by crowbar pair", script: printedCode, want: "ABCD-1234"},
		{name: "device connections off", script: "exit 1", wantErr: client.ErrPairFailed},
		{name: "no code line", script: "echo Address x", wantErr: client.ErrNoCode},
		{name: "empty code", script: "echo 'Pairing code   '", wantErr: client.ErrNoCode},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cli := client.CLI{Binary: writeScript(t, tc.script)}
			got, err := client.MintCode(context.Background(), cli)
			require.ErrorIs(t, err, tc.wantErr)
			require.Equal(t, tc.want, got)
		})
	}
}

func TestMintCode_MissingBinary(t *testing.T) {
	_, err := client.MintCode(context.Background(), client.CLI{Binary: "/nonexistent/crowbar"})
	require.Error(t, err)
}
