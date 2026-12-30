package installation

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	domainhealth "github.com/char2cs/crowbar/api/internal/domain/extension/health"
	"github.com/char2cs/crowbar/api/internal/domain/extension/notice"
	"github.com/char2cs/crowbar/api/internal/domain/tool"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

type Reads interface {
	Review(
		ctx context.Context,
		id extension.ID,
	) (
		digest string,
		err error,
	)
	Waiting(
		ctx context.Context,
		id extension.ID,
	) (
		review notice.Review[registry.Entry],
		found bool,
		err error,
	)
	StatusLines(
		id extension.ID,
	) (
		lines []notice.StatusLine,
	)
	Facts(
		id extension.ID,
	) notice.Facts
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
	KeychainAvailable(
		ctx context.Context,
	) (
		available bool,
		err error,
	)
	Grants(
		ctx context.Context,
		id extension.ID,
	) (
		grants []registry.Grant,
		err error,
	)
}
