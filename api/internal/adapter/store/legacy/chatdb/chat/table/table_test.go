package table

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/chatdb"
)

func TestSelectList(t *testing.T) {
	tests := map[string]struct {
		cols []Col
		has  chatdb.ColumnSet
		want string
	}{
		"plain":          {cols: []Col{{Name: "a"}, {Name: "b"}}, has: chatdb.ColumnSet{"a": true, "b": true}, want: "a, b"},
		"coalesce":       {cols: []Col{{Name: "a", Or: "0"}}, has: chatdb.ColumnSet{"a": true}, want: "COALESCE(a, 0)"},
		"later missing":  {cols: []Col{{Name: "a", Later: true}}, has: chatdb.ColumnSet{}, want: "NULL"},
		"later fallback": {cols: []Col{{Name: "a", Later: true, Or: "''"}}, has: chatdb.ColumnSet{}, want: "''"},
		"later present":  {cols: []Col{{Name: "a", Later: true}}, has: chatdb.ColumnSet{"a": true}, want: "a"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tt.want, Table{Cols: tt.cols}.SelectList(tt.has))
		})
	}
}
