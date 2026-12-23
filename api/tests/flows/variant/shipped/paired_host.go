package shipped

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/engine/sandbox"
	"github.com/char2cs/crowbar/api/tests/flows/variant/endpoint"
	"github.com/char2cs/crowbar/api/tests/flows/variant/refuse"
)

const deviceName = "flows"

var ErrNotPaired = errors.New("shipped: the old host did not pair")

type Old struct {
	Name    string
	Address string
	Cert    string
	Code    string
	Link    endpoint.Link
}

func PairedHost(
	ctx context.Context,
	resolver endpoint.Resolver,
	app sandbox.Home,
	old Old,
) error {
	request, err := resolver.Resolve(daemon.V0, refuse.ActionPairRedeem, map[string]any{"code": old.Code, "name": deviceName})
	if err != nil {
		return fmt.Errorf("pair %q: %w", old.Name, err)
	}
	credential, err := redeem(ctx, old.Link, request)
	if err != nil {
		return fmt.Errorf("pair %q: %w", old.Name, err)
	}
	if err = keep(app, old, credential); err != nil {
		return fmt.Errorf("pair %q: %w", old.Name, err)
	}
	return nil
}

func redeem(
	ctx context.Context,
	link endpoint.Link,
	request binding.Request,
) (
	paired credential,
	err error,
) {
	response, err := link.Do(ctx, request)
	if err != nil {
		return credential{}, err
	}
	var reply struct {
		Data credential `json:"data"`
	}
	unreadable := response.Status != http.StatusOK || json.Unmarshal(response.Body, &reply) != nil
	if unreadable || reply.Data.Token == "" {
		return credential{}, fmt.Errorf("status %d: %s: %w", response.Status, response.Body, ErrNotPaired)
	}
	return reply.Data, nil
}
