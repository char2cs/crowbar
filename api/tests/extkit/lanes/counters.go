package lanes

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/extkit/session"
)

type lanesCounters struct {
	Instances int    `json:"instances"`
	Crashes   uint64 `json:"crashes"`
	LastLimit string `json:"lastLimit"`
}

func counters(
	ctx context.Context,
	s *session.Session,
	extension string,
) (
	counters lanesCounters,
	err error,
) {
	raw, err := s.Status(ctx, extension)
	if err != nil {
		return lanesCounters{}, err
	}
	if err = json.Unmarshal(raw, &counters); err != nil {
		return lanesCounters{}, fmt.Errorf("decode status %s: %w", extension, err)
	}
	return counters, nil
}
