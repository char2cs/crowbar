package decoration

import (
	"fmt"

	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/persisted"
)

const (
	countEveryEntry = `CREATE TRIGGER IF NOT EXISTS extension_decoration_counted
AFTER INSERT ON extension_decorations BEGIN
	INSERT INTO extension_decoration_counts (owner, file, value)
	VALUES (NEW.owner, NEW.target_kind = 'file', 1)
	ON CONFLICT (owner, file) DO UPDATE SET value = value + 1;
END`
	uncountEveryEntry = `CREATE TRIGGER IF NOT EXISTS extension_decoration_uncounted
AFTER DELETE ON extension_decorations BEGIN
	UPDATE extension_decoration_counts SET value = value - 1
	WHERE owner = OLD.owner AND file = (OLD.target_kind = 'file');
END`
	forgetCounts = `DELETE FROM extension_decoration_counts`
	recount      = `INSERT INTO extension_decoration_counts (owner, file, value)
SELECT owner, target_kind = 'file', COUNT(*) FROM extension_decorations GROUP BY 1, 2`
)

func Migrate(
	db *gorm.DB,
) error {
	err := db.AutoMigrate(&persisted.EntryRecord{}, &persisted.RevisionRecord{}, &persisted.CountRecord{})
	if err != nil {
		return fmt.Errorf("decoration: migrate: %w", err)
	}
	if err = db.Transaction(keepCounts); err != nil {
		return fmt.Errorf("decoration: migrate counts: %w", err)
	}
	return nil
}

func keepCounts(
	tx *gorm.DB,
) error {
	for _, statement := range []string{countEveryEntry, uncountEveryEntry, forgetCounts, recount} {
		if err := tx.Exec(statement).Error; err != nil {
			return fmt.Errorf("decoration: keep counts: %w", err)
		}
	}
	return nil
}
