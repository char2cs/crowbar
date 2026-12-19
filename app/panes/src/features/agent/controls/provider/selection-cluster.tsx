<<<<<<< HEAD:app/panes/src/features/agent/controls/selection-cluster.tsx
import type { AgentProvider } from '@/features/agent/api/provider/agent-provider'
import { AgentSelectionPicker } from '@/features/agent/controls/model/agent-selection-picker'
import { PermissionLevelChip } from '@/features/agent/composer/permission/permission-level-chip'
import type { PermissionTarget } from '@/features/agent/composer/permission/permission-target'
import { IS_MOBILE } from '@/lib/bridge/platform'
=======
import type { AgentProvider } from '@/features/agent/api/provider/agent-provider'
import { AgentSelectionPicker } from '@/features/agent/controls/model/agent-selection-picker'
import { PermissionLevelChip } from '@/features/agent/composer/permission/permission-level-chip'
import type { PermissionTarget } from '@/features/agent/composer/permission/permission-target'
import { IS_MOBILE } from '@/lib/bridge/platform'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/agent/controls/provider/selection-cluster.tsx

interface SelectionClusterProps {
  provider?: AgentProvider
  providers: AgentProvider[]
  model: string
  effort: string
  reportedModel?: string
  switchDisabled?: boolean
  hot?: boolean
  permission?: PermissionTarget
  onSelectionChange: (provider: string, model: string, effort: string) => void
}

export function SelectionCluster({
  provider,
  providers,
  model,
  effort,
  reportedModel,
  switchDisabled,
  hot,
  permission,
  onSelectionChange,
}: SelectionClusterProps) {
  return (
    <span className="selpos">
      <AgentSelectionPicker
        provider={provider}
        providers={providers}
        model={model}
        effort={effort}
        reportedModel={reportedModel}
        disabled={switchDisabled}
        hot={hot}
        permission={permission}
        onSelectionChange={onSelectionChange}
        unsetLabel="Default"
        modelUnsetLabel="Model"
      />
      {!IS_MOBILE && permission && <PermissionLevelChip target={permission} />}
    </span>
  )
}
