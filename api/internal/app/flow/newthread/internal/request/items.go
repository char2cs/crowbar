package request

import (
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

const NoValues = "{}"

func ItemID(
	entry Footer,
) string {
	return entry.Ext.String() + "/" + entry.Submit
}

func Others(
	declared []extension.ID,
	footer []Footer,
	owner extension.ID,
) (
	others []extension.ID,
) {
	for _, ext := range declared {
		others = appendOther(others, ext, owner)
	}
	for _, entry := range footer {
		others = appendOther(others, entry.Ext, owner)
	}
	return others
}

func appendOther(
	others []extension.ID,
	ext extension.ID,
	owner extension.ID,
) []extension.ID {
	if ext == owner || slices.Contains(others, ext) {
		return others
	}
	return append(others, ext)
}
