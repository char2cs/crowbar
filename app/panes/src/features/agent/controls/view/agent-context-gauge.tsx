import { useCallback, useRef, useState, type ReactElement } from 'react'
<<<<<<< HEAD:app/panes/src/features/agent/controls/agent-context-gauge.tsx
import type { AgentTelemetry } from '@/features/agent/api/usage/agent-telemetry'
import { Dropdown } from '@/components/ui/dropdown/dropdown'
import { WithTooltip } from '@/components/ui/tooltip/with-tooltip'
import { NativePlusMenuSheet } from '@/features/agent/composer/attach/picker/native-plus-menu-sheet'
=======
import type { AgentTelemetry } from '@/features/agent/api/usage/agent-telemetry'
import { Dropdown } from '@/components/ui/dropdown/dropdown'
import { WithTooltip } from '@/components/ui/tooltip/with-tooltip'
import { NativePlusMenuSheet } from '@/features/agent/composer/attach/picker/native-plus-menu-sheet'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/agent/controls/view/agent-context-gauge.tsx
import { hasNativeChrome } from '@/features/window/native-chrome/native-chrome-bridge'
import { IS_MOBILE } from '@/lib/bridge/platform'

const WARN_AT = 85
const FULL = 100
const COST_DIGITS = 4

const COMPACT_SHEET_ITEMS = [
  {
    id: 'compact',
    title: 'Compact conversation',
    icon: 'ArrowClockwise',
    hint: null,
    divider: false,
  },
]

interface GaugeProps {
  telemetry: AgentTelemetry | null
  compacting?: boolean
  onCompact?: () => void
}

function usedPercent(telemetry: AgentTelemetry | null): number | undefined {
  const used = telemetry?.context?.usedPercent
  return used === undefined ? undefined : Math.max(0, Math.min(FULL, used))
}

function contextTitle(telemetry: AgentTelemetry | null, onCompact: (() => void) | undefined) {
  const context = telemetry?.context
  if (!context) return onCompact ? 'Compact the conversation' : 'Context usage not reported yet'
  const tokens =
    context.usedTokens !== undefined && context.capacityTokens !== undefined
      ? [
          `${context.usedTokens.toLocaleString()} of ${context.capacityTokens.toLocaleString()} tokens`,
        ]
      : []
  const limits = (telemetry?.rateLimits ?? [])
    .filter((window) => window.usedPercent !== undefined)
    .map((window) => `${window.label || window.id}: ${Math.round(window.usedPercent ?? 0)}%`)
  const cost = telemetry?.cost?.totalUsd
  const spend = cost === undefined ? [] : [`$${cost.toFixed(COST_DIGITS)}`]
  return [...tokens, ...limits, ...spend].join(' · ')
}

function GaugeBody({ pct }: { pct: number | undefined }) {
  if (pct === undefined) return <span>context</span>
  return (
    <>
      <span>{Math.round(pct)}%</span>
      {!IS_MOBILE && <span className="word"> context</span>}
    </>
  )
}

function gaugeAttributes(pct: number | undefined, compacting: boolean | undefined) {
  const warn = compacting || (pct !== undefined && pct >= WARN_AT)
  return {
    className: 'ctx-pill',
    'data-testid': 'agent-context-gauge',
    'data-level': warn ? 'warn' : undefined,
  }
}

function Tipped({ tip, trigger }: { tip: string; trigger: ReactElement }) {
  return tip ? <WithTooltip trigger={trigger} content={tip} /> : trigger
}

function CompactMenu({
  open,
  anchorRef,
  onClose,
  onCompact,
}: {
  open: boolean
  anchorRef: React.RefObject<HTMLButtonElement | null>
  onClose: () => void
  onCompact: () => void
}) {
  const pick = () => {
    onClose()
    onCompact()
  }
  if (hasNativeChrome()) {
    return (
      <NativePlusMenuSheet
        open={open}
        title="Context"
        items={COMPACT_SHEET_ITEMS}
        onPick={pick}
        onClose={onClose}
      />
    )
  }
  return (
    <Dropdown
      isOpen={open}
      onClose={onClose}
      anchorRef={anchorRef}
      anchorSide="top"
      anchorAlign="end"
      className="chat-menu"
      items={[{ id: 'compact', label: 'Compact conversation', onClick: onCompact }]}
    />
  )
}

function CompactableGauge({
  telemetry,
  compacting,
  onCompact,
}: GaugeProps & { onCompact: () => void }) {
  const anchorRef = useRef<HTMLButtonElement>(null)
  const [open, setOpen] = useState(false)
  const close = useCallback(() => setOpen(false), [])
  const pct = usedPercent(telemetry)
  const onClick = () => (pct === undefined ? onCompact() : setOpen((was) => !was))
  const button = (
    <button
      ref={anchorRef}
      type="button"
      {...gaugeAttributes(pct, compacting)}
      aria-haspopup={pct === undefined ? undefined : 'menu'}
      aria-expanded={pct === undefined ? undefined : open}
      onClick={onClick}
    >
      <GaugeBody pct={pct} />
    </button>
  )
  return (
    <>
      <Tipped tip={contextTitle(telemetry, onCompact)} trigger={button} />
      <CompactMenu open={open} anchorRef={anchorRef} onClose={close} onCompact={onCompact} />
    </>
  )
}

export function AgentContextGauge({ telemetry, compacting, onCompact }: GaugeProps) {
  if (onCompact) {
    return <CompactableGauge telemetry={telemetry} compacting={compacting} onCompact={onCompact} />
  }
  const pct = usedPercent(telemetry)
  const gauge = (
    <span {...gaugeAttributes(pct, compacting)}>
      <GaugeBody pct={pct} />
    </span>
  )
  return <Tipped tip={contextTitle(telemetry, onCompact)} trigger={gauge} />
}
