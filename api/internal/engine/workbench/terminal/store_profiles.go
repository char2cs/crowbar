package terminal

import (
	"context"
	"fmt"

	"github.com/google/uuid"
)

type StoreProfiles struct {
	rows StoreRows[StoreProfile]
}

func NewStoreProfiles(
	rows StoreRows[StoreProfile],
) *StoreProfiles {
	return &StoreProfiles{rows: rows}
}

func (s *StoreProfiles) List(
	ctx context.Context,
) (
	profiles []StoreProfile,
	err error,
) {
	profiles, err = s.rows.FindAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("terminal: list profiles: %w", err)
	}
	return profiles, nil
}

func (s *StoreProfiles) Get(
	ctx context.Context,
	id string,
) (
	found StoreProfile,
	ok bool,
	err error,
) {
	row, err := s.rows.FindByKey(ctx, id)
	if err != nil {
		return StoreProfile{}, false, fmt.Errorf("terminal: get profile %s: %w", id, err)
	}
	if row == nil {
		return StoreProfile{}, false, nil
	}
	return *row, true, nil
}

func (s *StoreProfiles) Create(
	ctx context.Context,
	profile StoreProfile,
) (
	created StoreProfile,
	err error,
) {
	if profile.ID == "" {
		profile.ID = uuid.NewString()
	}
	if err := s.rows.Save(ctx, profile); err != nil {
		return StoreProfile{}, fmt.Errorf("terminal: create profile: %w", err)
	}
	return profile, nil
}

func (s *StoreProfiles) Update(
	ctx context.Context,
	profile StoreProfile,
) (
	updated StoreProfile,
	err error,
) {
	if profile.ID == "" {
		return StoreProfile{}, fmt.Errorf("terminal: update profile: %w", ErrProfileIDMissing)
	}
	if err := s.rows.Save(ctx, profile); err != nil {
		return StoreProfile{}, fmt.Errorf("terminal: update profile: %w", err)
	}
	return profile, nil
}

func (s *StoreProfiles) Delete(
	ctx context.Context,
	id string,
) error {
	if err := s.rows.Delete(ctx, id); err != nil {
		return fmt.Errorf("terminal: delete profile: %w", err)
	}
	return nil
}
