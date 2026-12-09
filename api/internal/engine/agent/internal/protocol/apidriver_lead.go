package protocol

import (
	"maps"
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
)

const (
	apidriverContextMoment = "context"
	apidriverLeadSeparator = "\n\n"
	apidriverTextKey       = "text"
)

func (drv *ApidriverDriver) injectAt(at string) *descriptor.InjectSpec {
	for index := range drv.spec.Inject {
		if drv.spec.Inject[index].At == at {
			return &drv.spec.Inject[index]
		}
	}
	return nil
}

func (drv *ApidriverDriver) armLead(values map[string]string) {
	step := drv.injectAt(apidriverContextMoment)
	if step == nil || step.PromptLead == "" {
		return
	}
	lead := mapping.Substitute(step.PromptLead, values)
	if strings.TrimSpace(lead) == "" {
		return
	}
	drv.mu.Lock()
	defer drv.mu.Unlock()
	drv.lead = lead
}

func (drv *ApidriverDriver) leadValues(values map[string]string) (
	led map[string]string,
	lead string,
) {
	drv.mu.Lock()
	lead = drv.lead
	drv.mu.Unlock()
	if lead == "" || values[apidriverTextKey] == "" {
		return values, ""
	}
	led = maps.Clone(values)
	led[apidriverTextKey] = lead + apidriverLeadSeparator + values[apidriverTextKey]
	return led, lead
}

func (drv *ApidriverDriver) spendLead(lead string) {
	if lead == "" {
		return
	}
	drv.mu.Lock()
	defer drv.mu.Unlock()
	if drv.lead == lead {
		drv.lead = ""
	}
}
