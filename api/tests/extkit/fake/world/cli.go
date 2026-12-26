package world

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/char2cs/crowbar/api/internal/core/home"
)

func runFakeCLI(
	args []string,
) (
	code int,
) {
	socket, err := readAddress()
	if err != nil || len(args) == 0 {
		return 1
	}
	method, path, body := http.MethodGet, "/v1/extensions", ""
	switch args[0] {
	case "install":
		method, body = http.MethodPost, `{"path":`+strconv.Quote(args[1])+`}`
	case "uninstall":
		method, path = http.MethodDelete, path+"/"+args[1]
	}
	caller := &http.Client{Transport: &http.Transport{DialContext: dialer(string(socket))}}
	request, err := http.NewRequestWithContext(context.Background(), method, "http://crowbar.local"+path, strings.NewReader(body))
	if err != nil {
		return 1
	}
	response, err := caller.Do(request)
	if err != nil {
		return 1
	}
	defer func() {
		if response.Body.Close() != nil {
			code = 1
		}
	}()
	var env struct{ Data json.RawMessage }
	if json.NewDecoder(response.Body).Decode(&env) != nil || response.StatusCode >= http.StatusBadRequest {
		return 1
	}
	if _, err := fmt.Fprintln(os.Stdout, string(cliData(args[0], env.Data))); err != nil {
		return 1
	}
	return 0
}

func cliData(
	command string,
	data json.RawMessage,
) json.RawMessage {
	var listed struct{ Extensions json.RawMessage }
	if command != "list" || json.Unmarshal(data, &listed) != nil {
		return data
	}
	return listed.Extensions
}

func dialer(
	socket string,
) func(context.Context, string, string) (net.Conn, error) {
	return func(
		ctx context.Context,
		_ string,
		_ string,
	) (
		net.Conn,
		error,
	) {
		return (&net.Dialer{}).DialContext(ctx, "unix", socket)
	}
}

func readAddress() (
	socket []byte,
	err error,
) {
	homeDir, err := home.Resolve()
	if err != nil {
		return nil, fmt.Errorf("read address: %w", err)
	}
	root, err := os.OpenRoot(homeDir.Root())
	if err != nil {
		return nil, fmt.Errorf("read address: %w", err)
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	socket, err = root.ReadFile(addressFile)
	if err != nil {
		return nil, fmt.Errorf("read address: %w", err)
	}
	return socket, nil
}
