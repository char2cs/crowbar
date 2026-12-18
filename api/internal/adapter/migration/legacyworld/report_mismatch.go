package legacyworld

import (
	"errors"
	"fmt"
)

var ErrReportMismatch = errors.New("migration: the report does not match the legacy home")

type ReportMismatch struct {
	Subject string
	Before  int64
	After   int64
}

func (m ReportMismatch) Error() string {
	return fmt.Sprintf("%s: %d before the migration, %d after", m.Subject, m.Before, m.After)
}

func (m ReportMismatch) Unwrap() error {
	return ErrReportMismatch
}
