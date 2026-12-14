package extkit

import (
	"encoding/json"
	"fmt"
)

type HarnessFrame struct {
	T     string          `json:"t"`
	Event string          `json:"event"`
	Kind  string          `json:"kind"`
	Raw   json.RawMessage `json:"-"`
}

func ParseFrame(
	raw []byte,
) (
	frame HarnessFrame,
	err error,
) {
	if err = json.Unmarshal(raw, &frame); err != nil {
		return HarnessFrame{}, fmt.Errorf("parse frame: %w", err)
	}
	frame.Raw = raw
	return frame, nil
}

func (f HarnessFrame) Is(
	name string,
) bool {
	if f.Event != "" {
		return f.Event == name
	}
	return f.T == name || f.Kind == name
}
