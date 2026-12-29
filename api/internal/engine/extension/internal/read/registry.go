package read

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension/notice"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	domainhealth "github.com/char2cs/crowbar/api/internal/domain/extension/health"
	"github.com/char2cs/crowbar/api/internal/domain/tool"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/health"
)

type Registry interface {
	Installed() []extension.ID
	Status(
		id extension.ID,
	) (
		status health.Status,
		err error,
	)
	On(
		id extension.ID,
	) bool
	StatusLines(
		id extension.ID,
	) (
		lines []notice.StatusLine,
	)
	Facts(
		id extension.ID,
	) notice.Facts
	KeychainAvailable(
		ctx context.Context,
	) (
		available bool,
		err error,
	)
	LeftOutBy(
		ctx context.Context,
		id extension.ID,
	) (
		by []tool.Limits,
		err error,
	)
	Health(
		id extension.ID,
	) domainhealth.Health
}
