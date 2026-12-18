package connectref

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
)

const (
	connectDefaultName = "connect"
	connectBearer      = "Bearer "
	connectAuthHeader  = "Authorization"
	connectSchemeWS    = "ws"
	connectSchemeWSS   = "wss"
)

func ResolveConnect(
	ctx context.Context,
	run ConnectExec,
	argv []string,
	env []string,
	fields ConnectFields,
	allowedHeaders []string,
) (
	endpoint ConnectEndpoint,
	err error,
) {
	name := connectDefaultName
	if len(argv) > 0 {
		name = argv[0]
	}
	if header, denied := connectDeniedHeader(fields, allowedHeaders); denied {
		return ConnectEndpoint{}, fmt.Errorf("connect: %s: header %q is not allowed", name, header)
	}
	out, err := run(ctx, argv, env)
	if err != nil {
		return ConnectEndpoint{}, fmt.Errorf("connect: %s: run: %w", name, err)
	}
	doc, err := connectDecodeOne(out)
	if err != nil {
		return ConnectEndpoint{}, fmt.Errorf("connect: %s: %w", name, err)
	}
	endpoint, err = connectMapFields(doc, fields)
	if err != nil {
		return ConnectEndpoint{}, fmt.Errorf("connect: %s: %w", name, err)
	}
	return endpoint, nil
}

func connectDeniedHeader(
	fields ConnectFields,
	allowedHeaders []string,
) (
	header string,
	denied bool,
) {
	for header := range fields.Headers {
		isAllowed := slices.ContainsFunc(allowedHeaders, func(allowed string) bool {
			return http.CanonicalHeaderKey(allowed) == http.CanonicalHeaderKey(header)
		})
		if !isAllowed {
			return header, true
		}
	}
	return "", false
}

func connectDecodeOne(out []byte) (
	doc map[string]any,
	err error,
) {
	decoder := json.NewDecoder(bytes.NewReader(out))
	if err = decoder.Decode(&doc); err != nil || doc == nil {
		return nil, errors.New("decode: stdout is not a JSON object")
	}
	if _, err = decoder.Token(); !errors.Is(err, io.EOF) {
		return nil, errors.New("stdout must be exactly one JSON object")
	}
	return doc, nil
}

func connectMapFields(
	doc map[string]any,
	fields ConnectFields,
) (
	endpoint ConnectEndpoint,
	err error,
) {
	endpoint = ConnectEndpoint{Header: http.Header{}}
	if endpoint.URL, err = connectURL(doc, fields); err != nil {
		return ConnectEndpoint{}, err
	}
	if endpoint.Protocols, err = connectProtocols(doc, fields); err != nil {
		return ConnectEndpoint{}, err
	}
	for header, path := range fields.Headers {
		if value, ok := mapping.Field(doc, path).(string); ok {
			endpoint.Header.Set(header, value)
		}
	}
	if err = connectCredential(doc, fields, endpoint.Header); err != nil {
		return ConnectEndpoint{}, err
	}
	return endpoint, nil
}

func connectURL(
	doc map[string]any,
	fields ConnectFields,
) (
	raw string,
	err error,
) {
	schemes := fields.Schemes
	if len(schemes) == 0 {
		schemes = []string{connectSchemeWS, connectSchemeWSS}
	}
	raw, isString := mapping.Field(doc, fields.URL).(string)
	parsed, parseErr := url.Parse(raw)
	unparsable := !isString || parseErr != nil
	if unparsable || !slices.Contains(schemes, parsed.Scheme) {
		return "", fmt.Errorf("field %q: want a %s URL string", fields.URL, strings.Join(schemes, " or "))
	}
	return raw, nil
}

func connectProtocols(
	doc map[string]any,
	fields ConnectFields,
) (
	protocols []string,
	err error,
) {
	if fields.Protocols == "" {
		return nil, nil
	}
	protocols, ok := connectStringList(mapping.Field(doc, fields.Protocols))
	if !ok {
		return nil, fmt.Errorf("field %q: want an array of strings", fields.Protocols)
	}
	return protocols, nil
}

func connectCredential(
	doc map[string]any,
	fields ConnectFields,
	header http.Header,
) error {
	if fields.Credential == "" {
		return nil
	}
	token, ok := mapping.Field(doc, fields.Credential).(string)
	if !ok || token == "" {
		return fmt.Errorf("field %q: want a non-empty string", fields.Credential)
	}
	header.Set(connectAuthHeader, connectBearer+token)
	return nil
}

func connectStringList(value any) (
	list []string,
	ok bool,
) {
	if value == nil {
		return nil, true
	}
	items, isList := value.([]any)
	if !isList {
		return nil, false
	}
	list = make([]string, 0, len(items))
	for _, item := range items {
		text, isString := item.(string)
		if !isString {
			return nil, false
		}
		list = append(list, text)
	}
	return list, true
}
