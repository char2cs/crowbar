import { useCallback, useRef, useState, type ReactElement } from 'react'
import type { AgentTelemetry } from '@/features/agent/api/agent-chat-reads'
import { Dropdown } from '@/components/ui/dropdown'
import { WithTooltip } from '@/components/ui/with-tooltip'
import { NativePlusMenuSheet } from '@/features/agent/composer/native-plus-menu-sheet'
import { hasNativeChrome } from '@/features/window/native-chrome/native-chrome-bridge'
import { IS_MOBILE } from '@/utils/platform'

const WARN_AT = 85

export function AgentContextGauge({
  telemetry,
  compacting,
  onCompact,
}: {
  telemetry: AgentTelemetry | null
  compacting?: boolean
  onCompact?: () => void
}) {
  const anchorRef = useRef<HTMLButtonElement>(null)
  const [open, setOpen] = useState(false)
  const close = useCallback(() => setOpen(false), [])
  const used = telemetry?.context?.usedPercent

  const pct = used === undefined ? undefined : Math.max(0, Math.min(100, used))
  const body =
    pct === undefined ? (
      <span>context</span>
    ) : (
      <>
        <span>{Math.round(pct)}%</span>
        {!IS_MOBILE && <span className="word"> context</span>}
      </>
    )
  const shared = {
    className: 'ctx-pill',
    'data-testid': 'agent-context-gauge',
    'data-level': compacting || (pct !== undefined && pct >= WARN_AT) ? 'warn' : undefined,
  }
  const tip = contextTitle(telemetry, !!onCompact)
  const tipped = (trigger: ReactElement) =>
    tip ? <WithTooltip trigger={trigger} content={tip} /> : trigger
  if (!onCompact) return tipped(<span {...shared}>{body}</span>)

  return (
    <>
      {tipped(
        <button
          ref={anchorRef}
          type="button"
          {...shared}
          aria-haspopup={pct === undefined ? undefined : 'menu'}
          aria-expanded={pct === undefined ? undefined : open}
          onClick={() => (pct === undefined ? onCompact() : setOpen((was) => !was))}
        >
          {body}
        </button>,
      )}
      {hasNativeChrome() ? (
        <NativePlusMenuSheet
          open={open}
          title="Context"
          items={[
            {
              id: 'compact',
              title: 'Compact conversation',
              icon: 'ArrowClockwise',
              hint: null,
              divider: false,
            },
          ]}
          onPick={() => {
            close()
            onCompact()
          }}
          onClose={close}
        />
      ) : (
        <Dropdown
          isOpen={open}
          onClose={close}
          anchorRef={anchorRef}
          anchorSide="top"
          anchorAlign="end"
          className="chat-menu"
          items={[{ id: 'compact', label: 'Compact conversation', onClick: onCompact }]}
        />
      )}
    </>
  )
}

function contextTitle(telemetry: AgentTelemetry | null, canCompact: boolean): string {
  const context = telemetry?.context
  if (!context) return canCompact ? 'Compact the conversation' : 'Context usage not reported yet'
  const parts: string[] = []
  if (context.usedTokens !== undefined && context.capacityTokens !== undefined) {
    parts.push(
      `${context.usedTokens.toLocaleString()} of ${context.capacityTokens.toLocaleString()} tokens`,
    )
  }
  for (const window of telemetry?.rateLimits ?? []) {
    if (window.usedPercent === undefined) continue
    parts.push(`${window.label || window.id}: ${Math.round(window.usedPercent)}%`)
  }
  const cost = telemetry?.cost?.totalUsd
  if (cost !== undefined) parts.push(`$${cost.toFixed(4)}`)
  return parts.join(' · ')
}
