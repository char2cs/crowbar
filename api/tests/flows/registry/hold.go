package registry

import (
	"errors"
	"fmt"
	"net/url"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

const quarantineWindow = 14 * 24 * time.Hour

var (
	ErrInvalidIssue      = errors.New("registry: quarantine needs an issue link")
	ErrInvalidWindow     = errors.New("registry: quarantine must end after it starts and last at most 14 days")
	ErrQuarantineExpired = errors.New("registry: quarantine expired")
)

type Hold struct {
	ID      scenario.ID `yaml:"id"`
	Issue   string      `yaml:"issue"`
	Since   time.Time   `yaml:"since"`
	Expires time.Time   `yaml:"expires"`
}

func (h Hold) Validate() error {
	if err := h.ID.Validate(); err != nil {
		return err
	}
	if !isIssueLink(h.Issue) {
		return fmt.Errorf("validate hold %s: %q: %w", h.ID, h.Issue, ErrInvalidIssue)
	}
	tooLong := h.Expires.Sub(h.Since) > quarantineWindow
	if tooLong || !h.Expires.After(h.Since) {
		return fmt.Errorf("validate hold %s: %w", h.ID, ErrInvalidWindow)
	}
	return nil
}

func (h Hold) Expired(now time.Time) bool {
	return !now.Before(h.Expires)
}

func isIssueLink(raw string) bool {
	link, err := url.Parse(raw)
	if err != nil {
		return false
	}
	hasTarget := link.Host != "" && link.Path != ""
	return link.IsAbs() && hasTarget
}
