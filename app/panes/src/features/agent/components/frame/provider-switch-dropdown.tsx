import { useRef, useState } from 'react'
import { CaretUpDown } from '@phosphor-icons/react'
<<<<<<< HEAD:app/panes/src/features/agent/components/provider-switch-dropdown.tsx
import { Dropdown } from '@/components/ui/dropdown/dropdown'
import { dropdownTriggerClassName } from '@/components/ui/dropdown/dropdown-styles'
import { WithTooltip } from '@/components/ui/tooltip/with-tooltip'
import { ProviderIcon } from '@/components/ui/chat/provider-icon'
import type { AgentProvider } from '@/features/agent/api/provider/agent-provider'
=======
import { Dropdown } from '@/components/ui/dropdown/dropdown'
import { dropdownTriggerClassName } from '@/components/ui/dropdown/dropdown-styles'
import { WithTooltip } from '@/components/ui/tooltip/with-tooltip'
import { ProviderIcon } from '@/components/ui/chat/provider-icon'
import type { AgentProvider } from '@/features/agent/api/provider/agent-provider'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/agent/components/frame/provider-switch-dropdown.tsx

const SWITCHER_WIDTH_PX = 180
const SWITCHER_WIDTH_CLASS = 'w-[180px]'
const CARET_PX = 12
const COMPACT_SHAPE =
  'provider-switch h-7 w-fit max-w-40 shrink-0 justify-between px-1.5 text-foreground'
const WIDE_SHAPE = `-mr-[9px] h-7 ${SWITCHER_WIDTH_CLASS} shrink-0 justify-between text-foreground`

interface ProviderSwitchDropdownProps {
  providers: AgentProvider[]
  currentProviderId: string
  onSwitch: (providerId: string) => void
  disabled?: boolean
  compact?: boolean
}

function SwitchTrigger({
  anchorRef,
  current,
  className,
  disabled,
  onToggle,
}: {
  anchorRef: React.RefObject<HTMLButtonElement | null>
  current: AgentProvider | undefined
  className: string
  disabled: boolean
  onToggle: () => void
}) {
  const trigger = (
    <button
      ref={anchorRef}
      type="button"
      disabled={disabled}
      onClick={onToggle}
      className={className}
    >
      <span className="flex min-w-0 items-center gap-1.5">
        {current && <ProviderIcon svg={current.icon} />}
        <span className="truncate">{current?.displayName ?? 'Provider'}</span>
      </span>
      <CaretUpDown size={CARET_PX} className="shrink-0 text-muted-foreground" />
    </button>
  )
  if (!disabled) return trigger
  return (
    <WithTooltip
      content="Wait for prompt delivery before switching providers"
      trigger={<span className="inline-flex *:pointer-events-none">{trigger}</span>}
    />
  )
}

function switchItems(others: AgentProvider[], onSwitch: (providerId: string) => void) {
  return others.map((provider) => ({
    id: provider.id,
    label: provider.displayName,
    icon: <ProviderIcon svg={provider.icon} />,
    onClick: () => onSwitch(provider.id),
  }))
}

export function ProviderSwitchDropdown({
  providers,
  currentProviderId,
  onSwitch,
  disabled = false,
  compact = false,
}: ProviderSwitchDropdownProps) {
  const [isOpen, setIsOpen] = useState(false)
  const anchorRef = useRef<HTMLButtonElement>(null)
  const current = providers.find((p) => p.id === currentProviderId)
  const others = providers.filter((p) => p.id !== currentProviderId && p.enabled)
  const menuProps = {
    isOpen: isOpen && !disabled,
    onClose: () => setIsOpen(false),
    anchorRef,
    anchorSide: 'top' as const,
    anchorAlign: 'end' as const,
    className: 'min-w-0',
    style: { width: SWITCHER_WIDTH_PX },
  }

  return (
    <>
      <SwitchTrigger
        anchorRef={anchorRef}
        current={current}
        className={dropdownTriggerClassName(compact ? COMPACT_SHAPE : WIDE_SHAPE, 'ghost')}
        disabled={disabled}
        onToggle={() => setIsOpen((open) => !open)}
      />
      {!disabled && others.length > 0 && (
        <Dropdown {...menuProps} items={switchItems(others, onSwitch)} />
      )}
      {!disabled && others.length === 0 && (
        <Dropdown {...menuProps}>
          <p className="ui-font ui-text-xs px-2 py-1.5 text-muted-foreground">
            No other provider is enabled. Turn one on in Settings to switch mid-chat — this
            conversation&apos;s context comes with you.
          </p>
        </Dropdown>
      )}
    </>
  )
}
