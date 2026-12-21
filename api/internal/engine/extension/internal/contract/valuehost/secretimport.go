package valuehost

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/outcome"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/processgate"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

type Secretimport struct {
	owner  extension.ID
	gate   *processgate.ProcessGate
	broker broker.Broker
}

func NewSecretimport(
	owner extension.ID,
	gate *processgate.ProcessGate,
	host broker.Broker,
) *Secretimport {
	return &Secretimport{owner: owner, gate: gate, broker: host}
}

func (s *Secretimport) Get(
	ctx context.Context,
	name string,
) (
	result witabi.Result[*string, wittypes.Error],
	err error,
) {
	if _, err = s.gate.Require(ctx, registry.SecretCapability); err != nil {
		return outcome.BrokerFailed[*string](err), nil
	}
	value, found, err := s.broker.Secrets.Get(s.owner.String(), name)
	if err != nil {
		return outcome.BrokerFailed[*string](err), nil
	}
	if !found {
		return outcome.Succeeded[*string](nil), nil
	}
	return outcome.Succeeded(&value), nil
}

func (s *Secretimport) Set(
	ctx context.Context,
	name string,
	value string,
) (
	result witabi.Result[witabi.Unit, wittypes.Error],
	err error,
) {
	if _, err = s.gate.Require(ctx, registry.SecretCapability); err != nil {
		return outcome.BrokerFailed[witabi.Unit](err), nil
	}
	return outcome.Unit(s.broker.Secrets.Set(s.owner.String(), name, value)), nil
}

func (s *Secretimport) Delete(
	ctx context.Context,
	name string,
) (
	result witabi.Result[witabi.Unit, wittypes.Error],
	err error,
) {
	if _, err = s.gate.Require(ctx, registry.SecretCapability); err != nil {
		return outcome.BrokerFailed[witabi.Unit](err), nil
	}
	return outcome.Unit(s.broker.Secrets.Delete(s.owner.String(), name)), nil
}
