package seed

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/extension/bundle"
)

func Seed(
	ctx context.Context,
	installer Installer,
	enroller Enroller,
	member bundle.Entry,
) error {
	unpacked, err := installer.Install(ctx, member.Package)
	if err != nil {
		return fmt.Errorf("bundled: install %s: %w", member.ID, err)
	}
	if err = enroller.Enroll(ctx, unpacked, member); err != nil {
		return fmt.Errorf("bundled: enroll %s: %w", member.ID, err)
	}
	return nil
}
