package extkit

import (
	"context"
	"encoding/json"
	"fmt"
)

type lanesCounters struct {
	Instances int    `json:"instances"`
	Crashes   uint64 `json:"crashes"`
	LastLimit string `json:"lastLimit"`
}

func (s *HarnessSession) counters(
	ctx context.Context,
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
