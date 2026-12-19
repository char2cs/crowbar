package session

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRow_TableName(t *testing.T) {
	tests := []struct {
		name string
		want string
	}{
		{name: "table", want: "terminal_sessions"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { assert.Equal(t, tt.want, Row{}.TableName()) })
	}
}
