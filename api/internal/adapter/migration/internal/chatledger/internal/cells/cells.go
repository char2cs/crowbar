package cells

import (
	"database/sql"
	"fmt"
	"strconv"
	"time"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/output"
)

type chatledgerCells struct {
	vals []sql.NullString
	next int
	Err  error
}

const (
	providerCellCount     = 3
	RunnerCellCount       = 4
	ConversationCellCount = 5
	InterruptionCellCount = 9
	TurnCellCount         = 16
	ToolCellCount         = 17
	ChoiceCellCount       = 19
	SubagentCellCount     = 8
)

func (c *chatledgerCells) take() sql.NullString {
	v := c.vals[c.next]
	c.next++
	return v
}

func (c *chatledgerCells) Str() string { return c.take().String }

func (c *chatledgerCells) fail(
	column string,
	value string,
	want string,
) {
	if c.Err == nil {
		c.Err = fmt.Errorf("%s %q: not %s", column, output.Clip(value, output.ValueBytes), want)
	}
}

func (c *chatledgerCells) Int(column string) int64 {
	v := c.take()
	n, err := strconv.ParseInt(v.String, 10, 64)
	if err != nil {
		c.fail(column, v.String, "an integer")
	}
	return n
}

func (c *chatledgerCells) Flag(column string) bool {
	v := c.take()
	b, err := strconv.ParseBool(v.String)
	if err != nil {
		c.fail(column, v.String, "a boolean")
	}
	return b
}

func (c *chatledgerCells) OptTime(column string) *time.Time {
	v := c.take()
	if !v.Valid {
		return nil
	}
	t, err := time.Parse(time.RFC3339Nano, v.String)
	if err != nil {
		c.fail(column, v.String, "an RFC 3339 time")
		return nil
	}
	t = t.UTC()
	return &t
}

func (c *chatledgerCells) Time(column string) time.Time {
	if t := c.OptTime(column); t != nil {
		return *t
	}
	return time.Time{}
}
