package spec

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestHeader(t *testing.T) {
	tests := []struct {
		name string
		call func() string
		want string
	}{
		{name: "primary screen", call: func() string { return Header(80, 24, 500) }, want: "CRWB1 80 24 0 500\n"},
		{name: "alternate screen", call: func() string { return AltHeader(80, 24, 500) }, want: "CRWB1 80 24 1 500\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { assert.Equal(t, tt.want, tt.call()) })
	}
}

func TestParseBlob_RoundTripsTheHeader(t *testing.T) {
	blob := []byte(AltHeader(120, 33, 777) + "payload")
	header, body := ParseBlob(blob)
	assert.Equal(t, Size{Cols: 120, Rows: 33, ScrollbackLines: 777}, header)
	assert.Equal(t, "payload", string(body))
}

func TestParseBlob_RejectsBadInput(t *testing.T) {
	tests := []struct {
		name string
		blob string
	}{
		{name: "no newline", blob: "CRWB1 1 2 3 4"},
		{name: "wrong magic", blob: "NOPE 1 2 3 4\nbody"},
		{name: "too few fields", blob: "CRWB1 1 2\nbody"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			header, body := ParseBlob([]byte(tt.blob))
			assert.Equal(t, Size{}, header)
			assert.Nil(t, body)
		})
	}
}
