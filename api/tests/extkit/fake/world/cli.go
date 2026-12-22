package world

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func runFakeCLI(
	args []string,
) int {
	homeDir := os.Getenv("CROWBAR_HOME")
	socket, err := os.ReadFile(filepath.Join(homeDir, addressFile))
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
	defer func() { _ = response.Body.Close() }()
	var env struct{ Data json.RawMessage }
	if json.NewDecoder(response.Body).Decode(&env) != nil || response.StatusCode >= http.StatusBadRequest {
		return 1
	}
	_, _ = fmt.Fprintln(os.Stdout, string(cliData(args[0], env.Data)))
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
