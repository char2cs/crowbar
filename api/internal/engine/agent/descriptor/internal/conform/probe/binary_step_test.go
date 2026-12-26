package probe_test

import (
	"context"
	"io"
	"os/exec"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/live"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/probe"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/providerport"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/step"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"
)

type fakeHost struct {
	descriptor spec.Descriptor
	output     string
	runErr     error
	dialed     bool
	endpoint   error
}

func (h fakeHost) Options() live.Options        { return live.Options{}.WithDefaults() }
func (h fakeHost) Descriptor() *spec.Descriptor { return &h.descriptor }
func (h fakeHost) Scratch() string              { return "" }
func (h fakeHost) Cwd() string                  { return "" }
func (h fakeHost) TemplateCtx(tmp string) template.Values {
	return template.Values{Tmp: tmp}
}

func (h fakeHost) Runtime() providerport.Runtime {
	return providerport.Runtime{Argv: h, Serving: h, Versions: h}
}

func (h fakeHost) RunCLI(
	context.Context,
	...string,
) (
	string,
	error,
) {
	return h.output, h.runErr
}

func (h fakeHost) APIDialed() bool { return h.dialed }

func (h fakeHost) APIServeArgv(template.Values) (
	[]string,
	bool,
) {
	return nil, false
}

func (h fakeHost) OpenServe(
	context.Context,
	*exec.Cmd,
) (
	io.Closer,
	error,
) {
	return nil, h.endpoint
}

func (h fakeHost) OpenEndpoint(
	context.Context,
	template.Values,
) (
	io.Closer,
	error,
) {
	return io.NopCloser(nil), h.endpoint
}

func (h fakeHost) CheckVersion(string) error { return h.runErr }

func spawning(cmd string) (host fakeHost) {
	host.descriptor.Spawn.Cmd = cmd
	return host
}

func TestBinary(t *testing.T) {
	cases := []struct {
		name string
		cmd  string
		want step.Status
	}{
		{"on the path", "sh", step.StatusPass},
		{"missing", "/nonexistent/cli", step.StatusFail},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := probe.Binary(t.Context(), spawning(tc.cmd))

			assert.Equal(t, tc.want, got.Status, got.Detail)
		})
	}
}
