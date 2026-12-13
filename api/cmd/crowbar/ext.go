package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/char2cs/crowbar/api/internal/core/gateway/transports"
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
)

const (
	extensionsPath    = "/v1/extensions"
	extensionDatabase = "extension.db"
	exitUsage         = 2
	exitUnreachable   = 19
	unreachableReason = "the Crowbar daemon accepted the connection but did not answer within %s"
	dialOperation     = "dial"
	flagJSON          = "json"
	desiredEnabled    = "enabled"
	stateQueueFailed  = "queue-failed"
	stateQueued       = "queued"
	keyID             = "id"
	keyVersion        = "version"
	keyState          = "state"
)

var (
	errNotRunning  = errors.New("crowbar daemon is not running")
	errUsage       = errors.New("usage")
	errUnreachable = errors.New("crowbar daemon unreachable")
)

type ext struct {
	socket  string
	timeout time.Duration
	local   *extension.Local
	out     io.Writer
	emit    func(io.Writer, any, string) error
}

func newExtDeps(
	cmd *cobra.Command,
) (
	deps ext,
	err error,
) {
	socket, err := transports.SocketPath("unix://")
	if err != nil {
		return ext{}, err
	}
	resolved, err := home.Resolve()
	if err != nil {
		return ext{}, fmt.Errorf("ext: %w", err)
	}
	asJSON, err := cmd.Flags().GetBool(flagJSON)
	if err != nil {
		return ext{}, usage(err)
	}
	deps = ext{
		socket:  socket,
		timeout: clientTimeout,
		local:   extension.NewLocal(resolved.Root(), filepath.Join(resolved.Store(), extensionDatabase), slog.Default()),
		out:     cmd.OutOrStdout(),
		emit:    emitText,
	}
	if asJSON {
		deps.emit = emitJSON
	}
	return deps, nil
}

func emitJSON(
	out io.Writer,
	value any,
	_ string,
) error {
	return json.NewEncoder(out).Encode(value)
}

func emitText(
	out io.Writer,
	_ any,
	text string,
) error {
	_, err := fmt.Fprintln(out, text)
	return err
}

func summary(
	id string,
	version string,
	state string,
) map[string]string {
	return map[string]string{keyID: id, keyVersion: version, keyState: state}
}

func (d ext) report(
	id string,
	version string,
	state string,
) error {
	return d.emit(d.out, summary(id, version, state), strings.Join(strings.Fields(id+" "+version+" "+state), " "))
}

func exitCodeOf(
	err error,
) int {
	switch {
	case errors.Is(err, errUsage):
		return exitUsage
	case errors.Is(err, errUnreachable):
		return exitUnreachable
	default:
		return extension.ExitOf(err.Error())
	}
}

func usage(
	err error,
) error {
	return fmt.Errorf("%w: %w", errUsage, err)
}

func newExtCmd() (
	cmd *cobra.Command,
) {
	cmd = &cobra.Command{
		Use:          "ext",
		Short:        "Install, uninstall and list extensions",
		SilenceUsage: true,
		Args:         cobra.NoArgs,
	}
	cmd.SetFlagErrorFunc(func(
		_ *cobra.Command,
		err error,
	) error {
		return usage(err)
	})
	cmd.AddCommand(newExtInstallCmd(), newExtUninstallCmd(), newExtListCmd())
	return cmd
}

func exactArgs(
	count int,
) cobra.PositionalArgs {
	return func(
		cmd *cobra.Command,
		args []string,
	) error {
		if err := cobra.ExactArgs(count)(cmd, args); err != nil {
			return usage(err)
		}
		return nil
	}
}

func call[T any](
	ctx context.Context,
	deps ext,
	method string,
	path string,
	body any,
) (
	data T,
	err error,
) {
	var zero T
	raw, err := deps.send(ctx, method, path, body)
	if err != nil {
		return zero, err
	}
	var env envelope[T]
	if err = json.Unmarshal(raw, &env); err != nil {
		return zero, fmt.Errorf("daemon returned an unreadable response: %w", err)
	}
	if !env.Success {
		return zero, errors.New(env.Error)
	}
	return env.Data, nil
}

func (d ext) send(
	ctx context.Context,
	method string,
	path string,
	body any,
) (
	raw []byte,
	err error,
) {
	payload, err := encodeBody(body)
	if err != nil {
		return nil, err
	}
	request, err := http.NewRequestWithContext(ctx, method, "http://unix"+path, payload)
	if err != nil {
		return nil, fmt.Errorf("ext: request: %w", err)
	}
	request.Header.Set("Content-Type", "application/json")
	response, err := d.client().Do(request)
	if err != nil {
		return nil, d.classify(err)
	}
	defer func() { err = errors.Join(err, response.Body.Close()) }()
	raw, err = io.ReadAll(response.Body)
	if err != nil {
		return nil, fmt.Errorf("ext: read response: %w", err)
	}
	return raw, nil
}

func encodeBody(
	body any,
) (
	reader io.Reader,
	err error,
) {
	if body == nil {
		return http.NoBody, nil
	}
	encoded, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("ext: encode request: %w", err)
	}
	return bytes.NewReader(encoded), nil
}

func isNotRunning(
	err error,
) bool {
	return errors.Is(err, errNotRunning)
}

func (d ext) client() *http.Client {
	return &http.Client{
		Timeout: d.timeout,
		Transport: &http.Transport{
			DialContext: func(
				ctx context.Context,
				_ string,
				_ string,
			) (
				net.Conn,
				error,
			) {
				return (&net.Dialer{}).DialContext(ctx, "unix", d.socket)
			},
		},
	}
}

func (d ext) classify(
	err error,
) error {
	var opErr *net.OpError
	if errors.As(err, &opErr) && opErr.Op == dialOperation {
		return errNotRunning
	}
	var timeout net.Error
	if errors.As(err, &timeout) && timeout.Timeout() {
		return fmt.Errorf("%w: "+unreachableReason, errUnreachable, d.timeout)
	}
	return fmt.Errorf("cannot reach the crowbar daemon: %w", err)
}
