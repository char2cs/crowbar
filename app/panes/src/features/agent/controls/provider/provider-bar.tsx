import type { ReactNode } from 'react'
<<<<<<< HEAD:app/panes/src/features/agent/controls/provider-bar.tsx
import type { AgentProvider } from '@/features/agent/api/provider/agent-provider'
import type { AgentTelemetry } from '@/features/agent/api/usage/agent-telemetry'
import { AgentContextGauge } from '@/features/agent/controls/view/agent-context-gauge'
import { SelectionCluster } from '@/features/agent/controls/provider/selection-cluster'
import type { PermissionTarget } from '@/features/agent/composer/permission/permission-target'
import { IS_MOBILE } from '@/lib/bridge/platform'
=======
import type { AgentProvider } from '@/features/agent/api/provider/agent-provider'
import type { AgentTelemetry } from '@/features/agent/api/usage/agent-telemetry'
import { AgentContextGauge } from '@/features/agent/controls/view/agent-context-gauge'
import { SelectionCluster } from '@/features/agent/controls/provider/selection-cluster'
import type { PermissionTarget } from '@/features/agent/composer/permission/permission-target'
import { IS_MOBILE } from '@/lib/bridge/platform'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/agent/controls/provider/provider-bar.tsx

interface ProviderBarProps {
  provider?: AgentProvider
  providers?: AgentProvider[]
  switchDisabled?: boolean
  model: string
  effort: string
  reportedModel?: string
  telemetry: AgentTelemetry | null
  onSelectionChange: (provider: string, model: string, effort: string) => void
  permission?: PermissionTarget
  compacting?: boolean
  modelHot?: boolean
  onCompact?: () => void
  viewSwitch?: ReactNode
}

export function ProviderBar({
  provider,
  providers,
  switchDisabled,
  model,
  effort,
  reportedModel,
  telemetry,
  onSelectionChange,
  permission,
  compacting,
  modelHot,
  onCompact,
  viewSwitch,
}: ProviderBarProps) {
  return (
    <div className="underbar" data-touch={IS_MOBILE || undefined}>
      <div className="left">
        <SelectionCluster
          provider={provider}
          providers={providers ?? []}
          model={model}
          effort={effort}
          reportedModel={reportedModel}
          switchDisabled={switchDisabled}
          permission={permission}
          hot={modelHot}
          onSelectionChange={onSelectionChange}
        />
      </div>
      {viewSwitch && <div className="mid">{viewSwitch}</div>}
      <div className="right">
        {compacting && <span className="ctx-compacting">Compacting…</span>}
        <AgentContextGauge telemetry={telemetry} compacting={compacting} onCompact={onCompact} />
      </div>
    </div>
  )
}
