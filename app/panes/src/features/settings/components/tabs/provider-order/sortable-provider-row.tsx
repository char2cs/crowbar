import { DotsSixVertical } from '@phosphor-icons/react'
import { useSortable } from '@dnd-kit/sortable'
import { CSS } from '@dnd-kit/utilities'
import { Badge } from '@/components/ui/badge/badge'
import { Button } from '@/components/ui/button/button'
import { ProviderIcon } from '@/components/ui/chat/provider-icon'
import { Switch } from '@/components/ui/toggle/switch'
import { WithTooltip } from '@/components/ui/tooltip/with-tooltip'
import { Label } from '@/components/ui/input/label'
import { cn } from '@/lib/styling/class-names'
import { IS_MOBILE } from '@/lib/shell/platform'
import { PROVIDER_COLUMN_CELL } from '@/features/settings/components/tabs/provider/provider-column-header'
import type { AgentProvider } from '@/features/agent/api/provider/agent-provider'
import type { RemovalTarget } from '@/features/settings/types/removal-target'
import type { ProviderToggle } from '@/features/settings/hooks/provider/provider-toggle'

interface ReorderHandleProps {
  provider: AgentProvider
  dragProps: Record<string, unknown>
}

interface SortableProviderRowProps {
  provider: AgentProvider
  onToggle: (change: ProviderToggle) => void
  onToggleTools: (change: ProviderToggle) => void
  onRemove: (target: RemovalTarget) => void
}

interface ProviderSwitchCellProps {
  testId: string
  label: string
  checked: boolean
  onChange: (checked: boolean) => void
}

function ConnectedDot({ provider }: { provider: AgentProvider }) {
  return (
    <span
      data-testid={`provider-connected-${provider.id}`}
      data-connected={provider.connected ? 'true' : 'false'}
      aria-label={provider.connected ? 'Installed' : 'Not installed'}
      className={cn(
        'size-2 shrink-0 rounded-full',
        provider.connected ? 'bg-success' : 'border border-muted-foreground/50 bg-transparent',
      )}
    />
  )
}

function ProviderConnectedCell({ provider }: { provider: AgentProvider }) {
  const connectedLabel = provider.connected ? 'Installed' : 'Not installed'
  return (
    <span className={PROVIDER_COLUMN_CELL}>
      <WithTooltip content={connectedLabel} trigger={<ConnectedDot provider={provider} />} />
    </span>
  )
}

function ProviderSwitchCell({ testId, label, checked, onChange }: ProviderSwitchCellProps) {
  return (
    <span className={PROVIDER_COLUMN_CELL}>
      <Switch
        data-testid={testId}
        aria-label={label}
        checked={checked}
        onChange={onChange}
        size="sm"
      />
    </span>
  )
}

function ReorderHandle({ provider, dragProps }: ReorderHandleProps) {
  return (
    <button
      type="button"
      aria-label={`Reorder ${provider.displayName}`}
      className="flex size-6 shrink-0 cursor-grab items-center justify-center rounded text-muted-foreground transition-colors hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none active:cursor-grabbing"
      {...dragProps}
    >
      <DotsSixVertical className="size-4" weight="bold" />
    </button>
  )
}

function ProviderName({
  provider,
  onRemove,
}: Pick<SortableProviderRowProps, 'provider' | 'onRemove'>) {
  return (
    <div className="flex min-w-0 flex-1 flex-wrap items-center gap-x-2 gap-y-1">
      <Label className="ui-font ui-text-sm min-w-0 cursor-default truncate font-normal text-foreground">
        {provider.displayName}
      </Label>
      {provider.custom && (
        <>
          <Badge variant="outline" size="sm">
            Custom
          </Badge>
          <Button
            size="xs"
            variant="ghost"
            aria-label={`Remove ${provider.displayName}`}
            onClick={() => onRemove({ id: provider.id, name: provider.displayName })}
          >
            Remove
          </Button>
        </>
      )}
    </div>
  )
}

export function SortableProviderRow({
  provider,
  onToggle,
  onToggleTools,
  onRemove,
}: SortableProviderRowProps) {
  const { attributes, listeners, setNodeRef, transform, transition, isDragging } = useSortable({
    id: provider.id,
  })

  return (
    <div
      ref={setNodeRef}
      style={{ transform: CSS.Transform.toString(transform), transition }}
      className={cn(
        'flex items-center gap-2',
        IS_MOBILE ? 'px-4 py-3' : 'rounded-lg px-1 py-2 transition-colors hover:bg-muted/50',
        isDragging ? 'relative z-10 opacity-40' : 'relative',
      )}
    >
      <ReorderHandle provider={provider} dragProps={{ ...attributes, ...listeners }} />
      <ProviderIcon svg={provider.icon} className="text-foreground" />
      <ProviderName provider={provider} onRemove={onRemove} />
      <ProviderConnectedCell provider={provider} />
      {provider.mcpSupported === false ? (
        <span className={PROVIDER_COLUMN_CELL} />
      ) : (
        <ProviderSwitchCell
          testId={`provider-tools-toggle-${provider.id}`}
          label={`Let ${provider.displayName} use Crowbar's tools`}
          checked={provider.mcpEnabled}
          onChange={(checked) => onToggleTools({ id: provider.id, enabled: checked })}
        />
      )}
      <ProviderSwitchCell
        testId={`provider-toggle-${provider.id}`}
        label={`Enable ${provider.displayName}`}
        checked={provider.enabled}
        onChange={(checked) => onToggle({ id: provider.id, enabled: checked })}
      />
    </div>
  )
}
