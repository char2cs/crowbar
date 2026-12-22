package fixture

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/convert"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/legacychat"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/output"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

func Nobody(
	string,
	string,
) (
	string,
	bool,
) {
	return "", false
}

func Convert(
	t *testing.T,
	in legacychat.Chat,
	owner output.Owner,
) output.Result {
	t.Helper()
	res, err := convert.Chat(in, owner)
	require.NoError(t, err)
	return res
}

func RowsOf(
	res output.Result,
	kind ledgerrow.Kind,
) (
	out []ledgerrow.Row,
) {
	for _, r := range res.Rows {
		if r.Kind == kind {
			out = append(out, r)
		}
	}
	return out
}

func Body[B any](
	t *testing.T,
	r ledgerrow.Row,
) (
	b B,
) {
	t.Helper()
	b, err := ledgerrow.DecodeBody[B](r)
	require.NoError(t, err)
	return b
}
