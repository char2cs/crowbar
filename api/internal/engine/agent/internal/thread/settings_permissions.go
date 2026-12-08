package thread

import "context"

type SettingsPermissions interface {
	Default(
		ctx context.Context,
	) (
		string,
		error,
	)
	Levels(
		ctx context.Context,
		providerID string,
	) (
		[]string,
		error,
	)
}
