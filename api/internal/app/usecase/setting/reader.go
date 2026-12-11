package setting

import (
	"context"

	domainsetting "github.com/char2cs/crowbar/api/internal/domain/setting"
)

type Reader interface {
	Get(
		ctx context.Context,
		key string,
		space string,
	) (
		value domainsetting.Value,
		err error,
	)
	ListCore(
		ctx context.Context,
		space string,
	) (
		values []domainsetting.Value,
		err error,
	)
	ListInstalled(
		ctx context.Context,
		space string,
	) (
		entries []ExtensionEntry,
		err error,
	)
}
