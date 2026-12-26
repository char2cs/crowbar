package session

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
)

const (
	decorationsPathFmt = "/v1/spaces/%s/decorations"
	subtitleSurface    = "row.subtitle"
)

type decorationItem = struct {
	Data json.RawMessage `json:"data"`
}

type Decorations struct {
	Entries []struct {
		TargetID string           `json:"targetId"`
		Surface  string           `json:"surface"`
		Items    []decorationItem `json:"items"`
	} `json:"entries"`
}

func DecorationsRequest(
	space string,
) binding.Request {
	return binding.Request{Method: http.MethodGet, Path: fmt.Sprintf(decorationsPathFmt, space)}
}

func ReadDecorations(
	ctx context.Context,
	open Session,
	space string,
) (
	held Decorations,
	err error,
) {
	read, err := open.Call(ctx, DecorationsRequest(space))
	if err != nil {
		return Decorations{}, fmt.Errorf("read decorations: %w", err)
	}
	if err = read.Data(&held); err != nil {
		return Decorations{}, fmt.Errorf("read decorations: %w", err)
	}
	return held, nil
}

func (d Decorations) Saying(
	text string,
) (
	folders []string,
	err error,
) {
	for _, entry := range d.Entries {
		if entry.Surface != subtitleSurface {
			continue
		}
		holds, decodeErr := anySays(entry.Items, text)
		if decodeErr != nil {
			return nil, fmt.Errorf("subtitle of %s: %w", entry.TargetID, decodeErr)
		}
		if holds {
			folders = append(folders, entry.TargetID)
		}
	}
	return folders, nil
}

func anySays(
	items []decorationItem,
	text string,
) (
	holds bool,
	err error,
) {
	for _, item := range items {
		holds, err = says(item.Data, text)
		stop := holds || err != nil
		if stop {
			return holds, err
		}
	}
	return false, nil
}

func says(
	data json.RawMessage,
	text string,
) (
	holds bool,
	err error,
) {
	var subtitle struct {
		Segments []struct {
			Text string `json:"text"`
		} `json:"segments"`
	}
	if err = json.Unmarshal(data, &subtitle); err != nil {
		return false, err
	}
	for _, segment := range subtitle.Segments {
		if segment.Text == text {
			return true, nil
		}
	}
	return false, nil
}

func (d Decorations) Subtitled(
	folder string,
) bool {
	for _, entry := range d.Entries {
		titled := entry.Surface == subtitleSurface && entry.TargetID == folder
		if titled {
			return true
		}
	}
	return false
}
