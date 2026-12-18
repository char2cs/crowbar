package table

import (
	"cmp"
	"database/sql"
	"strings"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/legacychat"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/legacydb"
)

type Table struct {
	Db, Name string
	Cols     []Col
	Order    string
	Scan     func(*legacychat.Reader, *sql.Rows) error
}

func (t Table) SelectList(has legacydb.ColumnSet) string {
	exprs := make([]string, len(t.Cols))
	for i, c := range t.Cols {
		switch {
		case !has[c.Name] && c.Later:
			exprs[i] = cmp.Or(c.Or, "NULL")
		case c.Or == "":
			exprs[i] = c.Name
		default:
			exprs[i] = "COALESCE(" + c.Name + ", " + c.Or + ")"
		}
	}
	return strings.Join(exprs, ", ")
}
