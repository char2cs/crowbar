package store

import (
	"github.com/char2cs/crowbar/api/internal/domain/space"
)

type Record struct {
	ID           string `gorm:"primaryKey"`
	Name         string
	Root         string
	Emoji        string
	HasImage     bool
	ImageVersion int64
	Position     int
	Theme        string
}

func (Record) TableName() string {
	return "spaces"
}

func recordOf(
	s space.Space,
) Record {
	return Record{
		ID:           s.ID,
		Name:         s.Name,
		Root:         s.Root,
		Emoji:        s.Icon.Emoji,
		HasImage:     s.Icon.HasImage,
		ImageVersion: s.Icon.ImageVersion,
		Position:     s.Order,
		Theme:        s.Theme,
	}
}

func spaceOf(
	r Record,
) space.Space {
	return space.Space{
		ID:   r.ID,
		Name: r.Name,
		Root: r.Root,
		Icon: space.Icon{
			Emoji:        r.Emoji,
			HasImage:     r.HasImage,
			ImageVersion: r.ImageVersion,
		},
		Order: r.Position,
		Theme: r.Theme,
	}
}

func spacesOf(
	records []Record,
) (
	spaces []space.Space,
) {
	spaces = make([]space.Space, 0, len(records))
	for _, r := range records {
		spaces = append(spaces, spaceOf(r))
	}
	return spaces
}
