package command

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/space"
)

func arrange(
	spaces []space.Space,
	id string,
	target int,
) []space.Space {
	arranged := slices.Clone(spaces)
	slices.SortFunc(
		arranged,
		func(
			a space.Space,
			b space.Space,
		) int {
			return cmp.Or(cmp.Compare(a.Order, b.Order), strings.Compare(a.ID, b.ID))
		},
	)
	at := slices.IndexFunc(arranged, func(s space.Space) bool { return s.ID == id })
	moved := arranged[at]
	arranged = slices.Delete(arranged, at, at+1)
	arranged = slices.Insert(arranged, min(max(target, 0), len(arranged)), moved)
	for i := range arranged {
		arranged[i].Order = i
	}
	return arranged
}

func changedAmong(
	before []space.Space,
	after []space.Space,
) []space.Space {
	return slices.DeleteFunc(slices.Clone(after), func(s space.Space) bool {
		return slices.Contains(before, s)
	})
}

func saveAllAndAnnounce(
	ctx context.Context,
	tx Tx,
	spaces []space.Space,
) error {
	for _, s := range spaces {
		if err := saveAndAnnounce(ctx, tx, s); err != nil {
			return err
		}
	}
	return nil
}

func write(
	ctx context.Context,
	tx Tx,
	s space.Space,
) error {
	if err := tx.Save(ctx, s); err != nil {
		return fmt.Errorf("space: write %s: %w", s.ID, err)
	}
	return nil
}

func saveAndAnnounce(
	ctx context.Context,
	tx Tx,
	s space.Space,
) error {
	if err := write(ctx, tx, s); err != nil {
		return err
	}
	return announce(ctx, tx, event.SpaceChanged, s)
}

func deleteAndAnnounce(
	ctx context.Context,
	tx Tx,
	s space.Space,
) error {
	if err := tx.Delete(ctx, s.ID); err != nil {
		return fmt.Errorf("space: delete %s: %w", s.ID, err)
	}
	return announce(ctx, tx, event.SpaceDeleted, s)
}

func announce(
	ctx context.Context,
	tx Tx,
	name event.Name,
	s space.Space,
) error {
	if err := tx.Announce(ctx, name, s); err != nil {
		return fmt.Errorf("space: announce %s: %w", s.ID, err)
	}
	return nil
}
