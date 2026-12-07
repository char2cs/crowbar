package command

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/space"
)

const changed event.Name = "space.changed"

const source = "space"

func writeAll(
	ctx context.Context,
	tx Tx,
	spaces []space.Space,
) error {
	for _, s := range spaces {
		if err := write(ctx, tx, s); err != nil {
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
	fact, err := encode(s)
	if err != nil {
		return fmt.Errorf("space: write %s: %w", s.ID, err)
	}
	if err := tx.Append(ctx, fact); err != nil {
		return fmt.Errorf("space: write %s: %w", s.ID, err)
	}
	return nil
}

func encode(
	s space.Space,
) (
	fact []byte,
	err error,
) {
	body, err := json.Marshal(payload{
		ID:           s.ID,
		Name:         s.Name,
		Root:         s.Root,
		Emoji:        s.Icon.Emoji,
		HasImage:     s.Icon.HasImage,
		ImageVersion: s.Icon.ImageVersion,
		Order:        s.Order,
	})
	if err != nil {
		return nil, fmt.Errorf("encode payload: %w", err)
	}
	fact, err = json.Marshal(event.Fact{
		ID:      uuid.NewString(),
		Name:    changed,
		Target:  s.ID,
		Space:   s.ID,
		Payload: body,
		Source:  source,
	})
	if err != nil {
		return nil, fmt.Errorf("encode fact: %w", err)
	}
	return fact, nil
}
