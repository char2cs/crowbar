package secrethost

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/gate"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/outcome"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

type Secret struct {
	owner  domain.ExtensionID
	gate   *gate.Gate
	broker *broker.Broker
}

func New(
	owner domain.ExtensionID,
	gate *gate.Gate,
	host *broker.Broker,
) *Secret {
	return &Secret{owner: owner, gate: gate, broker: host}
}

func (s *Secret) Get(
	ctx context.Context,
	name string,
) (
	result runtime.Result[*string, runtime.Error],
	err error,
) {
	if _, err = s.gate.Require(ctx, registry.SecretCapability); err != nil {
		return outcome.BrokerFailed[*string](err), nil
	}
	value, found, err := s.broker.SecretGet(s.owner.String(), name)
	if err != nil {
		return outcome.BrokerFailed[*string](err), nil
	}
	if !found {
		return outcome.Succeeded[*string](nil), nil
	}
	return outcome.Succeeded(&value), nil
}

func (s *Secret) Set(
	ctx context.Context,
	name string,
	value string,
) (
	result runtime.Result[runtime.Unit, runtime.Error],
	err error,
) {
	if _, err = s.gate.Require(ctx, registry.SecretCapability); err != nil {
		return outcome.BrokerFailed[runtime.Unit](err), nil
	}
	return outcome.Unit(s.broker.SecretSet(s.owner.String(), name, value)), nil
}

func (s *Secret) Delete(
	ctx context.Context,
	name string,
) (
	result runtime.Result[runtime.Unit, runtime.Error],
	err error,
) {
	if _, err = s.gate.Require(ctx, registry.SecretCapability); err != nil {
		return outcome.BrokerFailed[runtime.Unit](err), nil
	}
	return outcome.Unit(s.broker.SecretDelete(s.owner.String(), name)), nil
}
