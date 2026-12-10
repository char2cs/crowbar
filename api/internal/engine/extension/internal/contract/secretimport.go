package contract

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

type Secretimport struct {
	owner  domain.ExtensionID
	gate   *ProcessGate
	broker *broker.Broker
}

func NewSecretimport(
	owner domain.ExtensionID,
	gate *ProcessGate,
	host *broker.Broker,
) *Secretimport {
	return &Secretimport{owner: owner, gate: gate, broker: host}
}

func (s *Secretimport) Get(
	ctx context.Context,
	name string,
) (
	result runtime.Result[*string, runtime.Error],
	err error,
) {
	if _, err = s.gate.Require(ctx, registry.SecretCapability); err != nil {
		return brokerFailed[*string](err), nil
	}
	value, found, err := s.broker.SecretGet(s.owner.String(), name)
	if err != nil {
		return brokerFailed[*string](err), nil
	}
	if !found {
		return succeeded[*string](nil), nil
	}
	return succeeded(&value), nil
}

func (s *Secretimport) Set(
	ctx context.Context,
	name string,
	value string,
) (
	result runtime.Result[runtime.Unit, runtime.Error],
	err error,
) {
	if _, err = s.gate.Require(ctx, registry.SecretCapability); err != nil {
		return brokerFailed[runtime.Unit](err), nil
	}
	return unit(s.broker.SecretSet(s.owner.String(), name, value)), nil
}

func (s *Secretimport) Delete(
	ctx context.Context,
	name string,
) (
	result runtime.Result[runtime.Unit, runtime.Error],
	err error,
) {
	if _, err = s.gate.Require(ctx, registry.SecretCapability); err != nil {
		return brokerFailed[runtime.Unit](err), nil
	}
	return unit(s.broker.SecretDelete(s.owner.String(), name)), nil
}
