package permission

import (
	"bytes"
	"errors"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/refuse"
)

func decodeStrict(
	key string,
	node *yaml.Node,
	target any,
) error {
	raw, err := yaml.Marshal(node)
	if err != nil {
		return refuse.Reject(key, err.Error())
	}
	decoder := yaml.NewDecoder(bytes.NewReader(raw))
	decoder.KnownFields(true)
	if err = decoder.Decode(target); err != nil {
		return scoped(key, refuse.Classify(err))
	}
	return nil
}

func scoped(
	key string,
	err error,
) error {
	var inner refuse.BadPackage
	if !errors.As(err, &inner) || strings.HasPrefix(inner.Key, refuse.LinePrefix) {
		return refuse.Reject(key, errorReason(err))
	}
	return refuse.Reject(refuse.Member(key, inner.Key), inner.Reason)
}

func errorReason(err error) string {
	var inner refuse.BadPackage
	if errors.As(err, &inner) {
		return inner.Reason
	}
	return err.Error()
}
