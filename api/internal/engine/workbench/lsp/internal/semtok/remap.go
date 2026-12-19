package semtok

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/semtok/internal/legend"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/semtok/internal/shape"
)

const (
	tokenStride  = 5
	typeSlot     = 3
	modifierSlot = 4
)

var ErrMisalignedDelta = errors.New("semtok: delta edits are not token-aligned")

func (s Support) Remap(
	raw json.RawMessage,
) (
	json.RawMessage,
	error,
) {
	if isNull(raw) {
		return nil, nil
	}
	var result shape.Result
	if err := json.Unmarshal(raw, &result); err != nil {
		return nil, fmt.Errorf("semtok: decode: %w", err)
	}
	if result.Edits != nil {
		return s.remapDeltaResult(result)
	}
	if result.Data == nil {
		result.Data = []uint32{}
	}
	s.remapTokens(result.Data)
	return encode(shape.Tokens{ResultID: result.ResultID, Data: result.Data})
}

func (s Support) remapDeltaResult(
	result shape.Result,
) (
	json.RawMessage,
	error,
) {
	if err := s.remapDelta(*result.Edits); err != nil {
		return nil, err
	}
	return encode(shape.Delta{ResultID: result.ResultID, Edits: *result.Edits})
}

func compareEditStarts(
	a shape.Edit,
	b shape.Edit,
) int {
	return cmp.Compare(a.Start, b.Start)
}

func isNull(
	raw json.RawMessage,
) bool {
	return len(raw) == 0 || string(raw) == "null"
}

func encode(
	result any,
) (
	json.RawMessage,
	error,
) {
	encoded, err := json.Marshal(result)
	if err != nil {
		return nil, fmt.Errorf("semtok: encode: %w", err)
	}
	return encoded, nil
}

func (s Support) remapTokens(
	data []uint32,
) {
	s.remapFrom(data, 0)
}

func (s Support) remapDelta(
	edits []shape.Edit,
) error {
	sorted := slices.Clone(edits)
	slices.SortStableFunc(sorted, compareEditStarts)
	shift := 0
	for _, edit := range sorted {
		if shift%tokenStride != 0 {
			return ErrMisalignedDelta
		}
		s.remapFrom(edit.Data, int(edit.Start)+shift)
		shift += len(edit.Data) - int(edit.DeleteCount)
	}
	if shift%tokenStride != 0 {
		return ErrMisalignedDelta
	}
	return nil
}

func (s Support) remapFrom(
	data []uint32,
	offset int,
) {
	for k := range data {
		switch (offset + k) % tokenStride {
		case typeSlot:
			data[k] = s.mapType(data[k])
		case modifierSlot:
			data[k] = s.mapModifiers(data[k])
		}
	}
}

func (s Support) mapType(
	serverType uint32,
) uint32 {
	if int(serverType) < len(s.types) {
		return s.types[serverType]
	}
	return legend.Unstyled
}

func (s Support) mapModifiers(
	set uint32,
) (out uint32) {
	for index := 0; set != 0 && index < len(s.modMap); index++ {
		if set&1 != 0 {
			out |= s.modMap[index]
		}
		set >>= 1
	}
	return out
}
