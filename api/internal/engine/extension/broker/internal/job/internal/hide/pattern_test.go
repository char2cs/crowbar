package hide_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func everyByteEncoded(
	value string,
	digits string,
) (
	encoded string,
) {
	built := &strings.Builder{}
	for _, b := range []byte(value) {
		built.WriteByte('%')
		built.WriteByte(digits[b>>4])
		built.WriteByte(digits[b&0x0f])
	}
	return built.String()
}

func TestPattern_LeavesOtherTextAsItIs(t *testing.T) {
	tests := []struct {
		name   string
		values []string
		text   string
	}{
		{"with no values", nil, "s3cr3t stays 100% of +1"},
		{"with an empty value", []string{""}, "nothing to hide"},
		{"with the start of a value", []string{secret}, "ends in s3cr3t/t0k"},
		{"with a percent sign at the end", []string{secret}, "done 100%"},
		{"with line breaks", []string{secret}, "s3cr3t\n\n\n/t0ken"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.text, shown(t, tt.values, tt.text))
		})
	}
}
