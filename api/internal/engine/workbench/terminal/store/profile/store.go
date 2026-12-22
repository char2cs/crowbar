package profile

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/store"

	"github.com/google/uuid"
)

type Store struct {
	rows store.Table[Row]
}

func NewStore(
	rows store.Table[Row],
) *Store {
	return &Store{rows: rows}
}

func (s *Store) List(
	ctx context.Context,
) (
	profiles []Row,
	err error,
) {
	profiles, err = s.rows.FindAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("terminal: list profiles: %w", err)
	}
	return profiles, nil
}

func (s *Store) Get(
	ctx context.Context,
	id string,
) (
	found Row,
	ok bool,
	err error,
) {
	row, err := s.rows.FindByKey(ctx, id)
	if err != nil {
		return Row{}, false, fmt.Errorf("terminal: get profile %s: %w", id, err)
	}
	if row == nil {
		return Row{}, false, nil
	}
	return *row, true, nil
}

func (s *Store) Create(
	ctx context.Context,
	profile Row,
) (
	created Row,
	err error,
) {
	if profile.ID == "" {
		profile.ID = uuid.NewString()
	}
	if err := s.rows.Save(ctx, profile); err != nil {
		return Row{}, fmt.Errorf("terminal: create profile: %w", err)
	}
	return profile, nil
}

func (s *Store) Update(
	ctx context.Context,
	profile Row,
) (
	updated Row,
	err error,
) {
	if profile.ID == "" {
		return Row{}, fmt.Errorf("terminal: update profile: %w", ErrIDMissing)
	}
	if err := s.rows.Save(ctx, profile); err != nil {
		return Row{}, fmt.Errorf("terminal: update profile: %w", err)
	}
	return profile, nil
}

func (s *Store) Delete(
	ctx context.Context,
	id string,
) error {
	if err := s.rows.Delete(ctx, id); err != nil {
		return fmt.Errorf("terminal: delete profile: %w", err)
	}
	return nil
}
