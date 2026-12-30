package rest

import (
	"cmp"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/char2cs/crowbar/extensions/git/internal/forge/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/run"
	"github.com/char2cs/crowbar/extensions/guest/codec"
	"github.com/char2cs/crowbar/extensions/guest/problem"
)

const (
	apiCommand   = "api"
	hostFlag     = "--hostname"
	callTimeout  = time.Minute
	notRunReason = "%s could not be run. Check that it is installed."
	failedReason = "%s could not do this."
	toolPrefix   = "%s: "
)

type Client struct {
	Exec run.Exec
	Site fault.Site
	Cwd  string
	Host string
}

func (c Client) Get(
	path string,
	out any,
) error {
	return c.call(nil, out, path)
}

func (c Client) Send(
	method string,
	path string,
	body any,
	out any,
) error {
	sent, err := codec.EncodeJSON(body)
	if err != nil {
		return fmt.Errorf("rest: encode %s: %w", path, err)
	}
	return c.call(sent, out, path, "--method", method, "--header", "Content-Type: application/json", "--input", "-")
}

func (c Client) call(
	body []byte,
	out any,
	args ...string,
) error {
	done, err := c.Exec.Run(run.Call{
		Tool:    c.Site.Tool,
		Cwd:     c.Cwd,
		Args:    append(c.addressed(), args...),
		Stdin:   body,
		Timeout: callTimeout,
	})
	if err != nil {
		return c.notRun(err)
	}
	if done.ExitCode != 0 {
		return c.refused(done.Stderr)
	}
	if strings.TrimSpace(done.Stdout) == "" {
		return nil
	}
	if err = codec.DecodeJSON([]byte(done.Stdout), out); err != nil {
		return fmt.Errorf("rest: read the answer of %s: %w", c.Site.Tool, err)
	}
	return nil
}

func (c Client) addressed() []string {
	if c.Host == "" {
		return []string{apiCommand}
	}
	return []string{apiCommand, hostFlag, c.Host}
}

func (c Client) notRun(cause error) error {
	var known problem.Error
	passed := errors.As(cause, &known) && known.Kind != problem.KindUnavailable
	if passed {
		return known
	}
	return problem.Error{Kind: problem.KindUnavailable, Message: fmt.Sprintf(notRunReason, c.Site.Tool)}
}

func (c Client) refused(stderr string) error {
	if told, found := fault.Told(c.Site, stderr); found {
		return told
	}
	first, _, _ := strings.Cut(strings.TrimSpace(stderr), "\n")
	said := strings.TrimPrefix(first, fmt.Sprintf(toolPrefix, c.Site.Tool))
	return problem.Failed(cmp.Or(said, fmt.Sprintf(failedReason, c.Site.Name)))
}
