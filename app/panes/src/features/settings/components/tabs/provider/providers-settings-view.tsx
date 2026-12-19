import type { ReactNode } from 'react'
<<<<<<< HEAD:app/panes/src/features/settings/components/tabs/provider/providers-settings-view.tsx
import type { AgentProvider } from '@/features/agent/api/provider/agent-provider'
import { SettingsCard } from '@/features/settings/components/row/settings-card'
import Section from '@/features/settings/components/row/settings-section'
import { ProvidersListNotice } from '@/features/settings/components/tabs/provider/providers-list-notice'
import { SortableProviderList } from '@/features/settings/components/tabs/provider-order/sortable-provider-list'
=======
import type { AgentProvider } from '@/features/agent/api/provider/agent-provider'
import { SettingsCard } from '@/features/settings/components/row/settings-card'
import Section from '@/features/settings/components/row/settings-section'
import { ProvidersListNotice } from '@/features/settings/components/tabs/provider/providers-list-notice'
import { SortableProviderList } from '@/features/settings/components/tabs/provider-order/sortable-provider-list'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/settings/components/tabs/providers-settings-view.tsx
import type { AgentProvidersStatus } from '@/features/settings/stores/types/agent-providers-status'
import { cn } from '@/lib/styling/class-names'
import { IS_MOBILE } from '@/lib/bridge/platform'
import type { ProviderToggle } from '@/features/settings/hooks/provider/provider-toggle'

interface ProvidersSettingsViewProps {
  providers: AgentProvider[]
  status: AgentProvidersStatus
  onToggle: (change: ProviderToggle) => void
  onToggleTools: (change: ProviderToggle) => void
  onReorder: (orderedIds: string[]) => void
  permission: ReactNode
  descriptor?: ReactNode
  footer?: ReactNode
  onRetry?: () => void
}

function ProvidersIntro() {
  return (
    <div className={cn('mb-2', IS_MOBILE ? 'px-4' : 'px-1 py-1.5')}>
      {!IS_MOBILE && <h3 className="font-heading text-[32px] text-foreground">Agents</h3>}
      <p className="ui-font ui-text-sm text-muted-foreground">
        Agents are the coding CLIs Crowbar runs your chats on — Claude Code, Codex, and any others
        you add. Crowbar starts one for you when you open a chat, and each keeps its own session and
        login.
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
        />
      )}
      {footer}
    </Section>
  )
}
