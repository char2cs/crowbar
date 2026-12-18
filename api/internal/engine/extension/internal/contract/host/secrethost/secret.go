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

type Secret interface {
	Get(
		ctx context.Context,
		name string,
	) (
		result runtime.Result[*string, runtime.Error],
		err error,
	)
	Set(
		ctx context.Context,
		name string,
		value string,
	) (
		result runtime.Result[runtime.Unit, runtime.Error],
		err error,
	)
	Delete(
		ctx context.Context,
		name string,
	) (
		result runtime.Result[runtime.Unit, runtime.Error],
		err error,
	)
}
type secret struct {
	owner  domain.ExtensionID
	gate   gate.Gate
	broker *broker.Broker
}

func New(
	owner domain.ExtensionID,
	gate gate.Gate,
	host *broker.Broker,
) Secret {
	return &secret{owner: owner, gate: gate, broker: host}
}

func (s *secret) Get(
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

func (s *secret) Set(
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

func (s *secret) Delete(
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
