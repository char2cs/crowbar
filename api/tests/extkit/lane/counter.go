package lane

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/extkit/session"
)

type counter struct {
	Instances int    `json:"instances"`
	Crashes   uint64 `json:"crashes"`
	LastLimit string `json:"lastLimit"`
}

func counters(
	ctx context.Context,
	s *session.Session,
	extension string,
) (
	counters counter,
	err error,
) {
	raw, err := s.Status(ctx, extension)
	if err != nil {
		return counter{}, err
	}
	if err = json.Unmarshal(raw, &counters); err != nil {
		return counter{}, fmt.Errorf("decode status %s: %w", extension, err)
	}
	return counters, nil
}
