package cli_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/client/cli"

	"github.com/stretchr/testify/require"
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
		{name: "device connections off", script: "exit 1", wantErr: cli.ErrPairFailed},
		{name: "no code line", script: "echo Address x", wantErr: cli.ErrNoCode},
		{name: "empty code", script: "echo 'Pairing code   '", wantErr: cli.ErrNoCode},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			command := cli.CLI{Binary: writeScript(t, tc.script)}
			got, err := cli.MintCode(context.Background(), command)
			require.ErrorIs(t, err, tc.wantErr)
			require.Equal(t, tc.want, got)
		})
	}
}

func TestMintCode_MissingBinary(t *testing.T) {
	_, err := cli.MintCode(context.Background(), cli.CLI{Binary: "/nonexistent/crowbar"})
	require.Error(t, err)
}
