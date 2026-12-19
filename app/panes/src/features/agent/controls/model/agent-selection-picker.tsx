import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import { MagnifyingGlass as Search } from '@phosphor-icons/react'
<<<<<<< HEAD:app/panes/src/features/agent/controls/agent-selection-picker.tsx
import { Dropdown } from '@/components/ui/dropdown/dropdown'
import { Input } from '@/components/ui/input/input'
import { ProviderIcon } from '@/components/ui/chat/provider-icon'
import type { AgentProvider } from '@/features/agent/api/provider/agent-provider'
import type { PermissionLevel } from '@/features/agent/api/provider/permission-level'
import type { PermissionTarget } from '@/features/agent/composer/permission/permission-target'
import { usePermissionLevel } from '@/features/agent/composer/permission/use-permission-level'
import { useModelPickerOpen } from '@/features/agent/controls/model/model-picker-open'
=======
import { Dropdown } from '@/components/ui/dropdown/dropdown'
import { Input } from '@/components/ui/input/input'
import { ProviderIcon } from '@/components/ui/chat/provider-icon'
import type { AgentProvider } from '@/features/agent/api/provider/agent-provider'
import type { PermissionLevel } from '@/features/agent/api/provider/permission-level'
import type { PermissionTarget } from '@/features/agent/composer/permission/permission-target'
import { usePermissionLevel } from '@/features/agent/composer/permission/use-permission-level'
import { useModelPickerOpen } from '@/features/agent/controls/model/model-picker-open'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/agent/controls/model/agent-selection-picker.tsx
import { UpDownIcon } from '@/features/agent/shared/agent-icons'
import { isImeKey } from '@/lib/keyboard/is-ime-key'
import { cn } from '@/lib/styling/class-names'
import { hasNativeChrome } from '@/features/window/native-chrome/native-chrome-bridge'
import { IS_MOBILE } from '@/lib/bridge/platform'
import {
  effortLabel,
  effortLevelsFor,
  resolveEffort,
<<<<<<< HEAD:app/panes/src/features/agent/controls/agent-selection-picker.tsx
} from '@/features/agent/controls/model/agent-selection-efforts'
import { EffortSlider } from '@/features/agent/controls/provider/effort-slider'
import { MENU_ITEM_CLASS, MenuTick } from '@/features/agent/controls/view/menu-tick'
import { ModelSections } from '@/features/agent/controls/model/model-sections'
import { NativeModelPicker } from '@/features/agent/controls/model/native-model-picker'
import { buildSections, type ProviderSection } from '@/features/agent/controls/provider/provider-section'
import { WithTooltip } from '@/components/ui/tooltip/with-tooltip'
=======
} from '@/features/agent/controls/model/agent-selection-efforts'
import { EffortSlider } from '@/features/agent/controls/provider/effort-slider'
import { MENU_ITEM_CLASS, MenuTick } from '@/features/agent/controls/view/menu-tick'
import { ModelSections } from '@/features/agent/controls/model/model-sections'
import { NativeModelPicker } from '@/features/agent/controls/model/native-model-picker'
import { buildSections, type ProviderSection } from '@/features/agent/controls/provider/provider-section'
import { WithTooltip } from '@/components/ui/tooltip/with-tooltip'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/agent/controls/model/agent-selection-picker.tsx

const MENU_WIDTH_PX = 280
const CHEVRON_PX = 12
const SEARCH_ESCAPE = 'Escape'
const SEARCH_DOWN = 'ArrowDown'
const SEARCH_UP = 'ArrowUp'
const SEARCH_ENTER = 'Enter'

interface AgentSelectionPickerProps {
  provider?: AgentProvider
  providers: AgentProvider[]
  model: string
  effort: string
  disabled?: boolean
  hot?: boolean
  onSelectionChange: (provider: string, model: string, effort: string) => void
  unsetLabel?: string
  modelUnsetLabel?: string
  reportedModel?: string
  permission?: PermissionTarget
}

interface PermissionChoice {
  options: { value: PermissionLevel; label: string; description: string }[]
  level: PermissionLevel | ''
  onPick: (level: PermissionLevel) => void
}

function PermissionRadios({ options, level, onPick }: PermissionChoice) {
  return (
    <div role="group" aria-label="Permission level" className="border-border/60 border-t p-1">
      <div className="ui-font ui-text-sm px-2.5 py-1 text-muted-foreground">Permission</div>
      {options.map((opt) => (
        <button
          key={opt.value}
          type="button"
          role="menuitemradio"
          aria-checked={opt.value === level}
          onClick={() => onPick(opt.value)}
          className={cn(MENU_ITEM_CLASS, 'hover:bg-muted')}
        >
          <MenuTick shown={opt.value === level} />
          {opt.label}
        </button>
      ))}
    </div>
  )
}

function cancelFocus(frame: number, reset: () => void) {
  window.cancelAnimationFrame(frame)
  reset()
}

function useModelSearch({ open }: { open: boolean }) {
  const [query, setQuery] = useState('')
  const [highlight, setHighlight] = useState(0)
  const searchRef = useRef<HTMLInputElement>(null)
  const onQueryChange = (event: React.ChangeEvent<HTMLInputElement>) => {
    setQuery(event.target.value)
    setHighlight(0)
  }
  const reset = () => {
    setQuery('')
    setHighlight(0)
  }
  useEffect(() => {
    if (!open) return
    const frame = window.requestAnimationFrame(() => searchRef.current?.focus())
    return () => cancelFocus(frame, reset)
  }, [open])
  return { query, onQueryChange, highlight, setHighlight, searchRef }
}

type ModelSearch = ReturnType<typeof useModelSearch>
type FlatRow = { section: ProviderSection; row: ProviderSection['rows'][number] }

function highlightedRow(flatRows: FlatRow[], highlight: number): FlatRow | undefined {
  return flatRows[Math.max(0, Math.min(highlight, flatRows.length - 1))]
}

function useSearchKeys({
  flatRows,
  search,
  close,
  pick,
}: {
  flatRows: FlatRow[]
  search: ModelSearch
  close: () => void
  pick: (provider: AgentProvider, model: string) => void
}) {
  const { highlight, setHighlight } = search
  const lastRow = Math.max(0, flatRows.length - 1)
  const pickHighlighted = () => {
    const target = highlightedRow(flatRows, highlight)
    if (target) pick(target.section.provider, target.row.model)
  }
  const actions = new Map<string, () => void>([
    [SEARCH_ESCAPE, close],
    [SEARCH_DOWN, () => setHighlight(Math.min(highlight + 1, lastRow))],
    [SEARCH_UP, () => setHighlight(Math.max(highlight - 1, 0))],
    [SEARCH_ENTER, pickHighlighted],
  ])
  return (event: React.KeyboardEvent<HTMLInputElement>) => {
    if (isImeKey(event.nativeEvent)) return
    const action = actions.get(event.key)
    if (!action) return
    event.preventDefault()
    action()
  }
}

function PickerTrigger({
  anchorRef,
  props,
  isOpen,
  onToggle,
}: {
  anchorRef: React.RefObject<HTMLButtonElement | null>
  props: AgentSelectionPickerProps
  isOpen: boolean
  onToggle: () => void
}) {
  const { provider, model, effort, disabled, hot, reportedModel } = props
  const unsetLabel = props.unsetLabel ?? 'unset'
  const modelLabel = model || reportedModel || (props.modelUnsetLabel ?? unsetLabel)
  const effortLabelText = effort || unsetLabel
  return (
    <WithTooltip
      content={`${provider?.displayName ?? 'Agent'} — provider, model and effort.`}
      trigger={
        <button
          ref={anchorRef}
          type="button"
          disabled={disabled}
          data-testid="agent-selection-picker"
          aria-label={`Agent: ${provider?.displayName ?? 'none'}, model ${modelLabel}, effort ${effortLabelText}`}
          aria-haspopup="menu"
          aria-expanded={isOpen}
          onClick={onToggle}
          className="chip model max-w-56"
          data-hot={hot || undefined}
        >
          {provider && <ProviderIcon svg={provider.icon} className="selection-icon size-[13px]" />}
          <span className="truncate">
            {modelLabel}
            {(model || effort) && <span className="effort"> · {effortLabel(effortLabelText)}</span>}
          </span>
          <UpDownIcon size={CHEVRON_PX} className="shrink-0 opacity-55" />
        </button>
      }
    />
  )
}

function PickerMenu({
  search,
  onKeyDown,
  sections,
  props,
  permissionChoice,
  onPickModel,
  onPickEffort,
}: {
  search: ModelSearch
  onKeyDown: (event: React.KeyboardEvent<HTMLInputElement>) => void
  sections: ProviderSection[]
  props: AgentSelectionPickerProps
  permissionChoice: PermissionChoice | undefined
  onPickModel: (provider: AgentProvider, model: string) => void
  onPickEffort: (level: string) => void
}) {
  const { provider, model, effort } = props
  return (
    <div className="flex max-h-100 flex-col">
      <div className="border-border/60 border-b px-1.5 pb-1.5 pt-0.5">
        <Input
          ref={search.searchRef}
          type="text"
          placeholder="Search models&hellip;"
          value={search.query}
          onChange={search.onQueryChange}
          onKeyDown={onKeyDown}
          leftIcon={Search}
          size="sm"
        />
      </div>
      <div className="min-h-0 flex-1 overflow-y-auto p-1">
        <ModelSections
          sections={sections}
          query={search.query}
          highlight={search.highlight}
          onHighlight={search.setHighlight}
          onPick={onPickModel}
        />
      </div>
      <EffortSlider
        levels={effortLevelsFor(provider, model)}
        effort={effort}
        defaultEffort={provider?.defaultEfforts?.[model] ?? ''}
        onPick={onPickEffort}
      />
      {permissionChoice && <PermissionRadios {...permissionChoice} />}
    </div>
  )
}

function usePermissionChoice({
  open,
  permission,
}: {
  open: boolean
  permission: PermissionTarget | undefined
}): PermissionChoice | undefined {
  const level = usePermissionLevel(IS_MOBILE && open && permission ? permission : null)
  return level.options.length > 0 ? { ...level, onPick: level.setLevel } : undefined
}

function isCatalogued(candidate: AgentProvider): boolean {
  return (
    candidate.connected &&
    candidate.enabled &&
    candidate.modelSelect &&
    (candidate.models?.length ?? 0) > 0
  )
}

function useSections(
  providers: AgentProvider[],
  query: string,
  selection: { provider?: AgentProvider; model: string },
) {
  const { provider, model } = selection
  const sections = useMemo(
    () => buildSections(providers, query, { provider, model }),
    [providers, query, provider, model],
  )
  const flatRows = useMemo(
    () => sections.flatMap((section) => section.rows.map((row) => ({ section, row }))),
    [sections],
  )
  return { sections, flatRows }
}

type MenuProps = AgentSelectionPickerProps & {
  anchorRef: React.RefObject<HTMLButtonElement | null>
  catalogue: AgentProvider[]
  isOpen: boolean
  close: () => void
}

function useModelMenu({ provider, model, effort, onSelectionChange, ...menu }: MenuProps) {
  const { permission, catalogue, close, isOpen } = menu
  const search = useModelSearch({ open: isOpen })
  const permissionChoice = usePermissionChoice({ open: isOpen, permission })
  const { sections, flatRows } = useSections(catalogue, search.query, { provider, model })
  const pickModel = (target: AgentProvider, targetModel: string) => {
    onSelectionChange(target.id, targetModel, resolveEffort(target, targetModel, effort))
    close()
  }
  const onKeyDown = useSearchKeys({ flatRows, search, close, pick: pickModel })
  const pickEffort = (level: string) => onSelectionChange(provider?.id ?? '', model, level)
  return { search, permissionChoice, sections, pickModel, onKeyDown, pickEffort }
}

function AgentSelectionMenu(props: MenuProps) {
  const { provider, model, effort, onSelectionChange, catalogue, close, isOpen } = props
  const menu = useModelMenu(props)

  if (hasNativeChrome()) {
    return (
      <NativeModelPicker
        open={isOpen}
        providers={catalogue}
        provider={provider}
        model={model}
        effort={effort}
        permission={menu.permissionChoice}
        onSelectionChange={onSelectionChange}
        onClose={close}
      />
    )
  }
  return (
    <Dropdown
      isOpen={isOpen}
      onClose={close}
      anchorRef={props.anchorRef}
      anchorSide="top"
      anchorAlign="start"
      className="chat-menu"
      style={{ width: MENU_WIDTH_PX }}
    >
      <PickerMenu
        search={menu.search}
        onKeyDown={menu.onKeyDown}
        sections={menu.sections}
        props={props}
        permissionChoice={menu.permissionChoice}
        onPickModel={menu.pickModel}
        onPickEffort={menu.pickEffort}
      />
    </Dropdown>
  )
}

export function AgentSelectionPicker(props: AgentSelectionPickerProps) {
  const [isOpen, setOpen] = useModelPickerOpen(props.permission?.chatId)
  const anchorRef = useRef<HTMLButtonElement>(null)
  const catalogue = useMemo(() => props.providers.filter(isCatalogued), [props.providers])
  const close = useCallback(() => setOpen(false), [setOpen])

  if (catalogue.length === 0) return null

  return (
    <>
      <PickerTrigger
        anchorRef={anchorRef}
        props={props}
        isOpen={isOpen}
        onToggle={() => setOpen(!isOpen)}
      />
      <AgentSelectionMenu
        {...props}
        anchorRef={anchorRef}
        catalogue={catalogue}
        isOpen={isOpen}
        close={close}
      />
    </>
  )
}
