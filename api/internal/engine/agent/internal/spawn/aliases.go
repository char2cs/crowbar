package spawn

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn/internal/probeexec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn/internal/runproc"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn/internal/runstep"
)

type Acquire = runproc.Acquire

type AliasDescriptor = runstep.AliasDescriptor

type AliasDescriptorInjectStep = runstep.AliasDescriptorInjectStep

const DescriptorAPIDeliveryHTTP = runstep.DescriptorAPIDeliveryHTTP

const DescriptorAPIDeliveryWebsocket = runstep.DescriptorAPIDeliveryWebsocket

const DescriptorChannelAPI = runstep.DescriptorChannelAPI

const DescriptorChannelHooks = runstep.DescriptorChannelHooks

type ProbeCall = probeexec.ProbeCall

type ProbeEndpoint = probeexec.ProbeEndpoint

type ProbeExecutor = probeexec.ProbeExecutor

type Runner = runproc.Runner

type RunnerOptions = runproc.RunnerOptions

type Step = runstep.Step
