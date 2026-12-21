package conform

import (
	"context"
	"io"
	"os/exec"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"
)

type ServeOpener interface {
	OpenServe(
		ctx context.Context,
		command *exec.Cmd,
	) (io.Closer, error)

	OpenEndpoint(
		ctx context.Context,
		templates template.Values,
	) (io.Closer, error)
}
