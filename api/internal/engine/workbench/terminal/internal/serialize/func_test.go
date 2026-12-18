package serialize

import (
	"bytes"
	"testing"
)

func TestSerializeFuncDelegates(t *testing.T) {
	tests := []struct {
		name string
		want []byte
	}{
		{name: "payload", want: []byte("payload")},
		{name: "empty", want: []byte{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { assertSerializeFunc(t, tt.want) })
	}
}

func assertSerializeFunc(
	t *testing.T,
	want []byte,
) {
	t.Helper()
	s := serializeFunc(func(TerminalModel) []byte { return want })
	m, _ := New(10, 3, 10)
	defer m.Close()
	if got := s.Serialize(m); !bytes.Equal(got, want) {
		t.Fatalf("Serialize = %q, want %q", got, want)
	}
}
