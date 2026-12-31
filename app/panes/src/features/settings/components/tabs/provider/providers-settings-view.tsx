import type { ReactNode } from 'react'
import type { AgentProvider } from '@/features/agent/api/provider/agent-provider'
import { SettingsCard } from '@/features/settings/components/form/settings-card'
import Section from '@/features/settings/components/form/settings-section'
import { ProvidersListNotice } from '@/features/settings/components/tabs/provider/providers-list-notice'
import { SortableProviderList } from '@/features/settings/components/tabs/provider-order/sortable-provider-list'
import type { RemovalTarget } from '@/features/settings/types/removal-target'
import type { AgentProvidersStatus } from '@/features/settings/types/agent-providers-status'
import type { ProviderToggle } from '@/features/settings/hooks/provider/provider-toggle'

interface ProvidersSettingsViewProps {
  providers: AgentProvider[]
  status: AgentProvidersStatus
  onToggle: (change: ProviderToggle) => void
  onToggleTools: (change: ProviderToggle) => void
  onReorder: (orderedIds: string[]) => void
  onRemove: (target: RemovalTarget) => void
  permission: ReactNode
  descriptor?: ReactNode
  footer?: ReactNode
  onRetry?: () => void
}

function ProvidersIntro() {
  return (
    <div className="mb-2 px-1 py-1.5">
      <h3 className="font-heading text-[length:calc(32px*var(--app-ui-scale))] text-foreground">
        Agents
      </h3>
      <p className="ui-font ui-text-sm text-muted-foreground">
        Agents are the coding CLIs Crowbar runs your chats on — the ones it comes with and any
        others you add. Crowbar starts one for you when you open a chat, and each keeps its own
        session and login.
      </p>
    </div>
  )
}

export function ProvidersSettingsView({
  providers,
  status,
  onToggle,
  onToggleTools,
  onReorder,
  onRemove,
  permission,
  descriptor,
  footer,
  onRetry,
}: ProvidersSettingsViewProps) {
  return (
    <Section title="Agents" plain>
      <ProvidersIntro />
      {permission && <SettingsCard>{permission}</SettingsCard>}
      {descriptor}
      {providers.length === 0 ? (
        <ProvidersListNotice status={status} onRetry={onRetry} />
      ) : (
        <SortableProviderList
          providers={providers}
          onToggle={onToggle}
          onToggleTools={onToggleTools}
          onReorder={onReorder}
          onRemove={onRemove}
        />
      )}
      {footer}
    </Section>
  )
}
