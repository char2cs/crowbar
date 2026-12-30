package hide_test

import (
	"encoding/base64"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func wrapped(
	text string,
	width int,
) (
	lines string,
) {
	built := &strings.Builder{}
	for start := 0; start < len(text); start += width {
		built.WriteString(text[start:min(start+width, len(text))])
		built.WriteString("\r\n")
	}
	return built.String()
}

func TestForms_HidesAValueHoweverItStands(t *testing.T) {
	tests := []struct {
		name    string
		written string
	}{
		{"as it is", secret},
		{"in base64", base64.StdEncoding.EncodeToString([]byte(secret))},
		{"in base64 without padding", base64.RawStdEncoding.EncodeToString([]byte(secret))},
		{"in base64 for addresses", base64.URLEncoding.EncodeToString([]byte(secret))},
		{"in base64 wrapped into lines", wrapped(base64.StdEncoding.EncodeToString([]byte(secret)), 8)},
		{"escaped for a query", url.QueryEscape(secret)},
		{"escaped for a path", url.PathEscape(secret)},
		{"with every byte escaped", everyByteEncoded(secret, "0123456789ABCDEF")},
		{"with every byte escaped in small letters", everyByteEncoded(secret, "0123456789abcdef")},
		{"in base64 and then escaped", url.QueryEscape(base64.StdEncoding.EncodeToString([]byte(secret)))},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := shown(t, []string{secret}, "before "+tt.written+" after")

			assert.Contains(t, got, "before ***")
			assert.Contains(t, got, " after")
			assert.Less(t, len(got), len("before *** after")+len("=\r\n")+4)
		})
	}
}

func TestForms_HidesAValueInsideALongerBase64(t *testing.T) {
	tests := []struct {
		name string
		lead string
	}{
		{"at a byte that starts a group", "abc"},
		{"one byte into a group", "user"},
		{"two bytes into a group", "user:"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			encoded := base64.StdEncoding.EncodeToString([]byte(tt.lead + secret + "tail"))

			got := shown(t, []string{secret}, encoded)

			assert.Contains(t, got, "***")
			assert.Less(t, len(got), len(encoded)-len(secret))
		})
	}
}
