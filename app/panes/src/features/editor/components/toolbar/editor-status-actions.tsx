import { Check, SlidersHorizontal } from '@phosphor-icons/react'
import {
  Fragment,
  useEffect,
  useMemo,
  useRef,
  useState,
  type KeyboardEvent,
  type RefObject,
} from 'react'
import { useStore } from 'zustand'
import { useShallow } from 'zustand/react/shallow'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import type { WindowPaneState } from '@/features/panes/stores/window-pane-state'
import { setSyntaxHighlightingFilePath } from '@/features/editor/lib/grammar/syntax-highlighting'
import { isMarkdownPath } from '@/features/editor/markdown/is-markdown-path'
import { MarkdownViewToggle } from '@/features/editor/markdown/view/markdown-view-toggle'
import type { Position } from '@/features/editor/types/position'
import { useEditorStateStore } from '@/features/editor/stores/state-store'
import {
  getAllLanguages,
  getLanguageDisplayName,
  getLanguageIdFromPath,
} from '@/features/editor/lib/grammar/language-id'
import { useSettingsStore } from '@/features/settings/stores/settings-store'
import type { Settings } from '@/features/settings/types/settings'
import { Button } from '@/components/ui/button/button'
import { buttonVariants } from '@/components/ui/button/button-variants'
import { Dropdown } from '@/components/ui/dropdown/dropdown'
import { dropdownItemClassName } from '@/components/ui/context-menu/dropdown-styles'
import { cn } from '@/lib/styling/class-names'
import { LspStatusMenu } from './lsp-status-menu'
import { LITERAL_TEXT } from '@/lib/interaction/literal-text'

const BUTTON_TYPE = 'button'
const GHOST = 'ghost'
const BELOW = 'bottom'
const EDITOR = 'editor'
const DISPLAY_SEPARATOR_INDEX = 2
const MENU_WIDTH_CLASS = 'w-[220px] overflow-hidden rounded-lg p-1.5'
const statusChipClass =
  'ui-font inline-flex h-5 items-center self-center rounded-md border border-transparent px-1.5 ui-text-xs leading-none text-muted-foreground transition-colors hover:bg-muted hover:text-foreground'

const menuTriggerClass = cn(buttonVariants({ variant: GHOST }), 'rounded text-muted-foreground')

const menuItemClass =
  'ui-font flex w-full items-center justify-between gap-3 rounded-lg px-2.5 py-1.5 text-left ui-text-xs text-foreground transition-colors hover:bg-muted'

function getLanguageDisplayNameOrNull(languageId: string | null) {
  if (!languageId) return null
  return getLanguageDisplayName(languageId)
}

interface EditorStatusActionsProps {
  bufferId?: string
  editorViewKey?: string | null
}

interface ActiveBuffer {
  id: string
  path: string | undefined
  type: string
  workspaceId: string
  languageOverride: string | undefined
}

type BufferSnapshot = WindowPaneState['buffers'][number]
type ToggleKey = 'lineNumbers' | 'wordWrap' | 'parameterHints' | 'autoCompletion'

const TOGGLES: ReadonlyArray<{ id: string; label: string; key: ToggleKey }> = [
  { id: 'line-numbers', label: 'Line Numbers', key: 'lineNumbers' },
  { id: 'word-wrap', label: 'Word Wrap', key: 'wordWrap' },
  { id: 'parameter-hints', label: 'Parameter Hints', key: 'parameterHints' },
  { id: 'auto-completion', label: 'Auto Completion', key: 'autoCompletion' },
]

function snapshotBuffer(buffer: BufferSnapshot): ActiveBuffer {
  return {
    id: buffer.id,
    path: buffer.path,
    type: buffer.type,
    workspaceId: buffer.workspaceId,
    languageOverride: buffer.type === EDITOR ? buffer.languageOverride : undefined,
  }
}

function useActiveBuffer(bufferId: string | null): ActiveBuffer | null {
  return useStore(
    windowPaneStore,
    useShallow((state) => {
      const buffer = bufferId ? state.buffers.find((candidate) => candidate.id === bufferId) : null
      return buffer ? snapshotBuffer(buffer) : null
    }),
  )
}

function currentLanguageOf(activeBuffer: ActiveBuffer | null): string | null {
  if (activeBuffer?.type === EDITOR && activeBuffer.languageOverride) {
    return activeBuffer.languageOverride
  }
  return activeBuffer?.path ? getLanguageIdFromPath(activeBuffer.path) : null
}

function matchingLanguages(
  languages: Array<{ id: string; displayName: string }>,
  search: string,
): Array<{ id: string; displayName: string }> {
  if (!search) return languages
  const query = search.toLowerCase()
  return languages.filter(
    (lang) =>
      lang.displayName.toLowerCase().includes(query) || lang.id.toLowerCase().includes(query),
  )
}

async function applyLanguage(buffer: ActiveBuffer, languageId: string): Promise<void> {
  windowPaneStore.setState((state) => ({
    buffers: state.buffers.map((b) =>
      b.id === buffer.id && b.type === EDITOR ? { ...b, languageOverride: languageId } : b,
    ),
  }))
  if (buffer.path) await setSyntaxHighlightingFilePath(buffer.path)
}

function displayedCursor(
  editorViewKey: string | null | undefined,
  activeEditorViewKey: string | null,
  cursorPosition: Position,
): Position {
  if (!editorViewKey || activeEditorViewKey === editorViewKey) return cursorPosition
  const cached = useEditorStateStore.getState().actions.getCachedPosition(editorViewKey)
  return cached ?? { line: 0, column: 0, offset: 0 }
}

function CursorPositionChip({ editorViewKey }: { editorViewKey?: string | null }) {
  const activeEditorViewKey = useEditorStateStore.use.activeEditorViewKey()
  const cursorPosition = useEditorStateStore.use.cursorPosition()
  const displayedCursorPosition = useMemo(
    () => displayedCursor(editorViewKey, activeEditorViewKey, cursorPosition),
    [activeEditorViewKey, cursorPosition, editorViewKey],
  )

  return (
    <span className={statusChipClass}>
      {displayedCursorPosition.line + 1}:{displayedCursorPosition.column + 1}
    </span>
  )
}

function LanguageOption({
  language,
  selected,
  onSelect,
}: {
  language: { id: string; displayName: string }
  selected: boolean
  onSelect: () => void
}) {
  return (
    <Button
      type={BUTTON_TYPE}
      onClick={onSelect}
      variant={GHOST}
      compact
      className={dropdownItemClassName(cn('justify-between', selected && 'text-secondary'))}
      role="option"
      aria-selected={selected}
    >
      <span className="truncate">{language.displayName}</span>
      {selected && <Check className="shrink-0 text-secondary" />}
    </Button>
  )
}

function LanguageSearch({
  value,
  onChange,
  onEscape,
}: {
  value: string
  onChange: (value: string) => void
  onEscape: () => void
}) {
  const inputRef = useRef<HTMLInputElement>(null)
  useEffect(() => inputRef.current?.focus(), [])
  const onKeyDown = (event: KeyboardEvent<HTMLInputElement>) => {
    if (event.key === 'Escape') onEscape()
  }
  return (
    <div className="px-1.5 pb-1.5">
      <input
        {...LITERAL_TEXT}
        ref={inputRef}
        type="text"
        value={value}
        onChange={(event) => onChange(event.target.value)}
        onKeyDown={onKeyDown}
        placeholder="Search languages..."
        className="ui-font w-full rounded-md border border-border/70 bg-background px-2 py-1 ui-text-xs text-foreground outline-none placeholder:text-muted-foreground/50 focus:border-secondary/50"
        aria-label="Search languages"
      />
    </div>
  )
}

function LanguageList({
  languages,
  currentId,
  onSelect,
}: {
  languages: Array<{ id: string; displayName: string }>
  currentId: string | null
  onSelect: (languageId: string) => void
}) {
  return (
    <div className="max-h-[200px] overflow-y-auto">
      {languages.map((lang) => (
        <LanguageOption
          key={lang.id}
          language={lang}
          selected={lang.id === currentId}
          onSelect={() => onSelect(lang.id)}
        />
      ))}
      {languages.length === 0 && (
        <div className="px-2.5 py-2 text-center text-muted-foreground ui-text-xs">
          No languages found
        </div>
      )}
    </div>
  )
}

function LanguageButton({
  buttonRef,
  isOpen,
  label,
  onToggle,
}: {
  buttonRef: RefObject<HTMLButtonElement | null>
  isOpen: boolean
  label: string
  onToggle: () => void
}) {
  return (
    <Button
      ref={buttonRef}
      type={BUTTON_TYPE}
      onClick={onToggle}
      variant={GHOST}
      compact
      className={cn(
        statusChipClass,
        'min-w-0 cursor-pointer',
        isOpen && 'bg-muted text-foreground',
      )}
      aria-expanded={isOpen}
      aria-haspopup="listbox"
      tooltip="Select language mode"
      tooltipSide={BELOW}
    >
      {label}
    </Button>
  )
}

interface LanguageDropdownProps {
  isOpen: boolean
  anchorRef: RefObject<HTMLButtonElement | null>
  onClose: () => void
  search: string
  onSearch: (value: string) => void
  languages: Array<{ id: string; displayName: string }>
  currentId: string | null
  onSelect: (languageId: string) => void
}

function LanguageDropdown({
  isOpen,
  anchorRef,
  onClose,
  search,
  onSearch,
  languages,
  currentId,
  onSelect,
}: LanguageDropdownProps) {
  return (
    <Dropdown
      isOpen={isOpen}
      anchorRef={anchorRef}
      anchorSide={BELOW}
      anchorAlign="end"
      onClose={onClose}
      className={MENU_WIDTH_CLASS}
    >
      <LanguageSearch value={search} onChange={onSearch} onEscape={onClose} />
      <LanguageList languages={languages} currentId={currentId} onSelect={onSelect} />
    </Dropdown>
  )
}

function useLanguageOptions(activeBuffer: ActiveBuffer, search: string) {
  const allLanguages = useMemo(() => getAllLanguages(), [])
  const languages = useMemo(() => matchingLanguages(allLanguages, search), [allLanguages, search])
  return { currentId: currentLanguageOf(activeBuffer), languages }
}

function LanguageMenu({ activeBuffer }: { activeBuffer: ActiveBuffer }) {
  const [isOpen, setIsOpen] = useState(false)
  const [search, setSearch] = useState('')
  const buttonRef = useRef<HTMLButtonElement>(null)
  const { currentId, languages } = useLanguageOptions(activeBuffer, search)
  const close = () => {
    setIsOpen(false)
    setSearch('')
  }
  const toggle = () => {
    setIsOpen((open) => !open)
    setSearch('')
  }
  const select = async (languageId: string) => {
    if (languageId === currentId) return setIsOpen(false)
    await applyLanguage(activeBuffer, languageId)
    close()
  }
  return (
    <div className="relative flex h-5 items-center self-center">
      <LanguageButton
        buttonRef={buttonRef}
        isOpen={isOpen}
        label={getLanguageDisplayNameOrNull(currentId) || 'Plain Text'}
        onToggle={toggle}
      />
      <LanguageDropdown
        isOpen={isOpen}
        anchorRef={buttonRef}
        onClose={close}
        search={search}
        onSearch={setSearch}
        languages={languages}
        currentId={currentId}
        onSelect={(id) => void select(id)}
      />
    </div>
  )
}

function toggleBreadcrumbs(settings: Settings, updateSetting: UpdateSetting): void {
  void updateSetting('coreFeatures', {
    ...settings.coreFeatures,
    breadcrumbs: !settings.coreFeatures.breadcrumbs,
  })
}

function ViewOptionRow({
  option,
  separated,
}: {
  option: { label: string; checked: boolean; onToggle: () => void }
  separated: boolean
}) {
  return (
    <Fragment>
      {separated ? <div className="my-1 border-t border-border/70" /> : null}
      <ViewOption label={option.label} checked={option.checked} onToggle={option.onToggle} />
    </Fragment>
  )
}

type UpdateSetting = ReturnType<typeof useSettingsStore.getState>['updateSetting']

function buildViewOptions(settings: Settings, updateSetting: UpdateSetting) {
  const breadcrumbs = {
    id: 'breadcrumbs',
    label: 'Breadcrumbs',
    checked: settings.coreFeatures.breadcrumbs,
    onToggle: () => toggleBreadcrumbs(settings, updateSetting),
  }
  const toggles = TOGGLES.map(({ id, label, key }) => ({
    id,
    label,
    checked: settings[key],
    onToggle: () => void updateSetting(key, !settings[key]),
  }))
  return [breadcrumbs, ...toggles]
}

function ViewOption({
  label,
  checked,
  onToggle,
}: {
  label: string
  checked: boolean
  onToggle: () => void
}) {
  return (
    <Button type={BUTTON_TYPE} onClick={onToggle} variant={GHOST} compact className={menuItemClass}>
      <span>{label}</span>
      <span className="flex items-center gap-2">
        <span className="flex size-4 items-center justify-center">
          {checked ? <Check className="text-secondary" /> : null}
        </span>
      </span>
    </Button>
  )
}

function ViewMenu() {
  const settings = useSettingsStore((s) => s.settings)
  const updateSetting = useSettingsStore((s) => s.updateSetting)
  const [isOpen, setIsOpen] = useState(false)
  const buttonRef = useRef<HTMLButtonElement>(null)
  const options = buildViewOptions(settings, updateSetting)

  return (
    <div className="relative flex items-center self-center">
      <ViewMenuTrigger
        buttonRef={buttonRef}
        isOpen={isOpen}
        onToggle={() => setIsOpen((open) => !open)}
      />
      <Dropdown
        isOpen={isOpen}
        anchorRef={buttonRef}
        anchorSide={BELOW}
        anchorAlign="end"
        onClose={() => setIsOpen(false)}
        className={MENU_WIDTH_CLASS}
      >
        <div className="space-y-0.5">
          {options.map((option, index) => (
            <ViewOptionRow
              key={option.id}
              option={option}
              separated={index === DISPLAY_SEPARATOR_INDEX}
            />
          ))}
        </div>
      </Dropdown>
    </div>
  )
}

function ViewMenuTrigger({
  buttonRef,
  isOpen,
  onToggle,
}: {
  buttonRef: RefObject<HTMLButtonElement | null>
  isOpen: boolean
  onToggle: () => void
}) {
  return (
    <Button
      ref={buttonRef}
      type={BUTTON_TYPE}
      onClick={onToggle}
      variant={GHOST}
      compact
      className={cn(menuTriggerClass, isOpen && 'border-border/60 bg-muted/80 text-foreground')}
      aria-label="Editor preferences"
      tooltip="Editor preferences"
      tooltipSide={BELOW}
    >
      <span className="flex size-full items-center justify-center">
        <SlidersHorizontal />
      </span>
    </Button>
  )
}

export function EditorStatusActions({ bufferId, editorViewKey }: EditorStatusActionsProps = {}) {
  const resolvedBufferId = useStore(
    windowPaneStore,
    (state) => bufferId ?? state.panes[state.activePaneId]?.activeEditorTabId ?? null,
  )
  const activeBuffer = useActiveBuffer(resolvedBufferId)
  const isEditor = activeBuffer?.type === EDITOR

  return (
    <>
      <CursorPositionChip editorViewKey={editorViewKey} />

      {isEditor && <LanguageMenu activeBuffer={activeBuffer} />}

      {isEditor && activeBuffer.path && isMarkdownPath(activeBuffer.path) && (
        <MarkdownViewToggle bufferId={activeBuffer.id} />
      )}

      {isEditor && activeBuffer.path && (
        <LspStatusMenu workspaceId={activeBuffer.workspaceId} path={activeBuffer.path} />
      )}

      <ViewMenu />
    </>
  )
}
