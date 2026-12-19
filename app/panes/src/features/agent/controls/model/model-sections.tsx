<<<<<<< HEAD:app/panes/src/features/agent/controls/model-sections.tsx
import { ProviderIcon } from '@/components/ui/chat/provider-icon'
import type { AgentProvider } from '@/features/agent/api/provider/agent-provider'
import { cn } from '@/lib/styling/class-names'
import { MENU_ITEM_CLASS, MenuTick } from '@/features/agent/controls/view/menu-tick'
import type { ProviderSection } from '@/features/agent/controls/provider/provider-section'
=======
import { ProviderIcon } from '@/components/ui/chat/provider-icon'
import type { AgentProvider } from '@/features/agent/api/provider/agent-provider'
import { cn } from '@/lib/styling/class-names'
import { MENU_ITEM_CLASS, MenuTick } from '@/features/agent/controls/view/menu-tick'
import type { ProviderSection } from '@/features/agent/controls/provider/provider-section'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/agent/controls/model/model-sections.tsx

type ModelRow = ProviderSection['rows'][number]

function ModelRowButton({
  row,
  highlighted,
  onHover,
  onPick,
}: {
  row: ModelRow
  highlighted: boolean
  onHover: () => void
  onPick: () => void
}) {
  return (
    <button
      type="button"
      role="menuitem"
      onClick={onPick}
      onMouseEnter={onHover}
      className={cn(
        MENU_ITEM_CLASS,
        'transition-colors',
        highlighted ? 'bg-muted' : 'hover:bg-muted',
      )}
    >
      <MenuTick shown={row.picked} />
      <span className="min-w-0 flex-1 truncate">{row.model}</span>
    </button>
  )
}

function SectionBlock({
  section,
  highlight,
  onHighlight,
  onPick,
}: {
  section: ProviderSection
  highlight: number
  onHighlight: (index: number) => void
  onPick: (provider: AgentProvider, model: string) => void
}) {
  return (
    <div>
      <div className="ui-font ui-text-sm flex items-center gap-1.5 px-2.5 py-1 text-muted-foreground">
        <ProviderIcon svg={section.provider.icon} className="size-3" />
        <span>{section.provider.displayName}</span>
      </div>
      {section.rows.map((row, index) => (
        <ModelRowButton
          key={row.model}
          row={row}
          highlighted={section.start + index === highlight}
          onHover={() => onHighlight(section.start + index)}
          onPick={() => onPick(section.provider, row.model)}
        />
      ))}
    </div>
  )
}

export function ModelSections({
  sections,
  query,
  highlight,
  onHighlight,
  onPick,
}: {
  sections: ProviderSection[]
  query: string
  highlight: number
  onHighlight: (index: number) => void
  onPick: (provider: AgentProvider, model: string) => void
}) {
  if (sections.length === 0) {
    return (
      <p className="px-2.5 py-6 text-center text-muted-foreground text-xs">
        No matches for &ldquo;{query}&rdquo;
      </p>
    )
  }
  return sections.map((section) => (
    <SectionBlock
      key={section.provider.id}
      section={section}
      highlight={highlight}
      onHighlight={onHighlight}
      onPick={onPick}
    />
  ))
}
