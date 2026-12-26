package spawn

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	modelspawn "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawnarg"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn/internal/probeexec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn/internal/runproc"
)

type Acquire = spawnarg.Acquire

type AliasDescriptor = descriptor.Descriptor

type AliasDescriptorInjectStep = descriptor.InjectStep

const DescriptorAPIDeliveryHTTP = descriptor.APIDeliveryHTTP

const DescriptorAPIDeliveryWebsocket = descriptor.APIDeliveryWebsocket

const DescriptorChannelAPI = descriptor.ChannelAPI

const DescriptorChannelHooks = descriptor.ChannelHooks

type ProbeCall = probeexec.Call

type ProbeEndpoint = probeexec.Endpoint

type ProbeExecutor = probeexec.Executor

type Runner = runproc.Runner

type RunnerOptions = spawnarg.RunnerOptions

type Step = modelspawn.Step
