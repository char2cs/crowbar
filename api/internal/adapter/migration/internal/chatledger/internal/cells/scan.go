package cells

import (
	"database/sql"
	"fmt"
)

func ScanCells(
	rows *sql.Rows,
	n int,
) (
	c *Row,
	err error,
) {
	c = &Row{vals: make([]sql.NullString, n)}
	dest := make([]any, n)
	for i := range c.vals {
		dest[i] = &c.vals[i]
	}
	if err := rows.Scan(dest...); err != nil {
		return nil, fmt.Errorf("scan: %w", err)
	}
	return c, nil
}
