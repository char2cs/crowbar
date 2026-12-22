package confighost

import (
	"context"

	witsecret "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/secret"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/processgate"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/witresult"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

type secretImport struct {
	owner  extension.ID
	gate   processgate.Requirer
	broker broker.Broker
}

func NewSecret(
	owner extension.ID,
	gate processgate.Requirer,
	host broker.Broker,
) witsecret.Host {
	return &secretImport{owner: owner, gate: gate, broker: host}
}

func (s *secretImport) Get(
	ctx context.Context,
	name string,
) (
	result witabi.Result[*string, wittypes.Error],
	err error,
) {
	if _, err = s.gate.Require(ctx, registry.SecretCapability); err != nil {
		return witresult.BrokerFailed[*string](err), nil
	}
	value, found, err := s.broker.Secrets.Get(s.owner.String(), name)
	if err != nil {
		return witresult.BrokerFailed[*string](err), nil
	}
	if !found {
		return witresult.Succeeded[*string](nil), nil
	}
	return witresult.Succeeded(&value), nil
}

func (s *secretImport) Set(
	ctx context.Context,
	name string,
	value string,
) (
	result witabi.Result[witabi.Unit, wittypes.Error],
	err error,
) {
	if _, err = s.gate.Require(ctx, registry.SecretCapability); err != nil {
		return witresult.BrokerFailed[witabi.Unit](err), nil
	}
	return witresult.Unit(s.broker.Secrets.Set(s.owner.String(), name, value)), nil
}

func (s *secretImport) Delete(
	ctx context.Context,
	name string,
) (
	result witabi.Result[witabi.Unit, wittypes.Error],
	err error,
) {
	if _, err = s.gate.Require(ctx, registry.SecretCapability); err != nil {
		return witresult.BrokerFailed[witabi.Unit](err), nil
	}
	return witresult.Unit(s.broker.Secrets.Delete(s.owner.String(), name)), nil
}
