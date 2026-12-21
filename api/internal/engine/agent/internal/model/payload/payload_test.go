package payload_test

import (
	"encoding/json"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/mapwalk"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/payload"
)

func TestScalar_RendersEveryScalarShape(t *testing.T) {
	d := map[string]any{
		"s": "text", "b": true, "f64": float64(1.5), "f32": float32(2.5),
		"i": int(3), "i64": int64(4), "num": json.Number("7"),
		"nil": nil, "obj": map[string]any{"a": 1},
	}
	for _, tc := range []struct {
		path   string
		want   string
		wantOK bool
	}{
		{"s", "text", true},
		{"b", "true", true},
		{"f64", "1.5", true},
		{"f32", "2.5", true},
		{"i", "3", true},
		{"i64", "4", true},
		{"num", "7", true},
		{"nil", "", false},
		{"obj", "", false},
		{"absent", "", false},
	} {
		got, ok := payloadOf(d).Scalar(tc.path)
		if got != tc.want || ok != tc.wantOK {
			t.Errorf("Scalar(%q) = (%q,%v), want (%q,%v)", tc.path, got, ok, tc.want, tc.wantOK)
		}
	}
}

func TestCaptured_FlagsNumbersAndBoolsAsLiterals(t *testing.T) {
	d := map[string]any{"s": "text", "n": float64(3), "b": true, "obj": map[string]any{}}
	for _, tc := range []struct {
		path    string
		text    string
		literal bool
		ok      bool
	}{
		{"s", "text", false, true},
		{"n", "3", true, true},
		{"b", "true", true, true},
		{"obj", "", false, false},
		{"absent", "", false, false},
	} {
		text, literal, ok := payloadOf(d).Captured(tc.path)
		matches := text == tc.text && literal == tc.literal && ok == tc.ok
		if !matches {
			t.Errorf("Captured(%q) = (%q,%v,%v), want (%q,%v,%v)", tc.path, text, literal, ok, tc.text, tc.literal, tc.ok)
		}
	}
}

func doc() map[string]any {
	return map[string]any{
		"session_id": "s-1",
		"tool_input": map[string]any{
			"command":   "ls -la",
			"file_path": "",
		},
		"turn":  map[string]any{"lastAgentMessage": "done"},
		"item":  map[string]any{"type": "commandExecution", "id": "i-1"},
		"usage": map[string]any{"inputTokens": float64(1200)},
		"questions": []any{
			map[string]any{"header": "Pick", "multiSelect": true},
		},
		"done": true,
	}
}

func payloadOf(doc map[string]any) payload.Payload[string] {
	return payload.Payload[string]{
		Decoded: doc,
		Resolve: mapwalk.Walk,
	}
}
