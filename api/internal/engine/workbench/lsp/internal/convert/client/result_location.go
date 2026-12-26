package client

import (
	"encoding/json"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/lsp/span"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/convert/inbound"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/convert/wire"
)

func LocationsFromResult(
	raw json.RawMessage,
) (
	locs []span.Location,
	err error,
) {
	if isNull(raw) {
		return nil, nil
	}
	if raw[0] == '[' {
		return locationsFromArray(raw)
	}
	return locationFromObject(raw)
}

func locationsFromArray(
	raw json.RawMessage,
) (
	locs []span.Location,
	err error,
) {
	var arr []wire.Location
	if err := json.Unmarshal(raw, &arr); err != nil {
		return nil, fmt.Errorf("convert: locations array: %w", err)
	}
	return inbound.LocationsFromLSP(arr), nil
}

func locationFromObject(
	raw json.RawMessage,
) (
	locs []span.Location,
	err error,
) {
	var one wire.Location
	if err := json.Unmarshal(raw, &one); err != nil {
		return nil, fmt.Errorf("convert: location object: %w", err)
	}
	return inbound.LocationsFromLSP([]wire.Location{one}), nil
}
