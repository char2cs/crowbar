import { ArrowCounterClockwise as RotateCcw } from '@phosphor-icons/react'
import React from 'react'
import { SectionRowVisibilityContext } from '@/features/settings/components/form/settings-section'
import { settingRowMatchesQuery } from '@/features/settings/lib/search/settings-row-search'
import { useSettingsStore } from '@/features/settings/stores/settings-store'
import { Button } from '@/components/ui/button/button'
import { Label } from '@/components/ui/input/label'
import { cn } from '@/lib/styling/class-names'
import { IS_MOBILE } from '@/lib/shell/platform'

const LAYOUT_INLINE = 'inline'
const INTERACTIVE_SELECTOR =
  "button:not(:disabled), input:not(:disabled), select:not(:disabled), textarea:not(:disabled), [role='button'], [role='switch'], [tabindex]:not([tabindex='-1'])"
const PASSTHROUGH_SELECTOR =
  "button, input, select, textarea, a, label, [role='button'], [role='switch'], [data-slot='button'], [data-setting-interactive-root='true']"
const PRIMARY_CONTROL_SELECTOR =
  "[data-setting-primary-control='true'], [data-setting-interactive-root='true']"
const SEGMENTED_CONTROL_SELECTOR = "[data-setting-segmented-control='true']"
const SEGMENTED_ACTIVE_ATTRIBUTE = 'data-setting-segmented-active'
const CHECK_INPUT_TYPES = ['checkbox', 'radio']

type RowLayout = 'inline' | 'stacked'

interface SettingRowProps {
  label: string
  labelAccessory?: React.ReactNode
  description?: React.ReactNode
  children: React.ReactNode
  className?: string
  onReset?: () => void
  canReset?: boolean
  resetLabel?: string
  layout?: RowLayout
  activatesOnTap?: boolean
}

interface RowTextProps {
  label: string
  labelId: string
  labelAccessory?: React.ReactNode
  description?: React.ReactNode
  descriptionId: string
  reset: ResetControlProps
}

interface ResetControlProps {
  label: string
  onReset?: () => void
  canReset: boolean
}

function findPrimaryInteractive(controlRoot: HTMLElement | null): HTMLElement | null {
  if (!controlRoot) return null

  const primaryInteractive =
    controlRoot.querySelector<HTMLElement>(PRIMARY_CONTROL_SELECTOR) ??
    controlRoot.querySelector<HTMLElement>(INTERACTIVE_SELECTOR)

  if (!primaryInteractive) return null

  return primaryInteractive.matches(INTERACTIVE_SELECTOR)
    ? primaryInteractive
    : primaryInteractive.querySelector<HTMLElement>(INTERACTIVE_SELECTOR)
}

function cycleSegmentedControl(segmentedControl: HTMLElement): boolean {
  const segmentedItems = Array.from(
    segmentedControl.querySelectorAll<HTMLElement>("[role='button']"),
  ).filter((item) => !item.hasAttribute('disabled'))
  if (segmentedItems.length === 0) return false

  const activeIndex = segmentedItems.findIndex(
    (item) => item.getAttribute(SEGMENTED_ACTIVE_ATTRIBUTE) === 'true',
  )
  const nextItem = segmentedItems[activeIndex >= 0 ? (activeIndex + 1) % segmentedItems.length : 0]
  nextItem?.focus()
  nextItem?.click()
  return true
}

function isTextEntry(control: HTMLElement): control is HTMLInputElement {
  return control instanceof HTMLInputElement && !CHECK_INPUT_TYPES.includes(control.type)
}

function activateControl(control: HTMLElement): void {
  const opensPopup = control.getAttribute('role') === 'combobox'
  const isExpandable = control.getAttribute('aria-expanded') != null
  if (opensPopup || isExpandable) {
    control.focus()
    control.click()
    return
  }

  control.focus()
  if (isTextEntry(control)) return control.select?.()
  control.click()
}

function activateRow(event: React.MouseEvent<HTMLDivElement>, controlRoot: HTMLElement | null) {
  const target = event.target as HTMLElement
  if (target.closest(PASSTHROUGH_SELECTOR)) return

  const segmentedControl = controlRoot?.querySelector<HTMLElement>(SEGMENTED_CONTROL_SELECTOR)
  if (segmentedControl && cycleSegmentedControl(segmentedControl)) return

  const firstInteractive = findPrimaryInteractive(controlRoot)
  if (firstInteractive) activateControl(firstInteractive)
}

function useRowSearchMatch(rowId: string, label: string, description: React.ReactNode) {
  const searchQuery = useSettingsStore((state) => state.search.query)
  const reportRowVisibility = React.useContext(SectionRowVisibilityContext)
  const matchesSearch = settingRowMatchesQuery(searchQuery, label, description)

  React.useEffect(() => {
    if (!reportRowVisibility) return
    reportRowVisibility(rowId, matchesSearch)
    return () => reportRowVisibility(rowId, null)
  }, [reportRowVisibility, rowId, matchesSearch])

  return matchesSearch
}

function useControlAria(
  controlRef: React.RefObject<HTMLDivElement | null>,
  labelId: string,
  descriptionId: string,
  description: React.ReactNode,
) {
  React.useLayoutEffect(() => {
    const control = findPrimaryInteractive(controlRef.current)
    if (!control) return

    const isNamed = control.getAttribute('aria-labelledby') || control.getAttribute('aria-label')
    if (!isNamed) control.setAttribute('aria-labelledby', labelId)

    const needsDescription = description && !control.getAttribute('aria-describedby')
    if (needsDescription) control.setAttribute('aria-describedby', descriptionId)
  }, [controlRef, description, descriptionId, labelId])
}

function rowClassName(layout: RowLayout, className?: string): string {
  const mobileLayout =
    layout === LAYOUT_INLINE ? 'items-center gap-3' : 'flex-col items-stretch gap-2'
  return cn(
    'flex justify-between',
    IS_MOBILE
      ? cn('px-4 py-3', mobileLayout)
      : 'items-center gap-3 rounded-lg px-1 py-2 transition-colors hover:bg-muted/50 focus-within:bg-muted/50 max-[640px]:flex-col max-[640px]:items-stretch max-[640px]:gap-2',
    className,
  )
}

function controlClassName(layout: RowLayout): string {
  return cn(
    'ui-font ui-text-sm [--app-ui-badge-height:1.5rem] [--app-ui-button-compact-height:1.5rem] [--app-ui-button-compact-min-width:1.5rem] [--app-ui-button-height:1.5rem] [--app-ui-button-min-width:1.5rem] [--app-ui-control-font-size:var(--ui-text-sm)]',
    IS_MOBILE && layout === LAYOUT_INLINE
      ? 'flex max-w-[55%] min-w-0 shrink-0 justify-end [&_[data-slot=number-input]]:w-36 [&_[data-slot=select-trigger]]:w-40 [&_[data-slot=select-trigger]]:max-w-full'
      : 'shrink-0 max-[640px]:w-full max-[640px]:shrink max-[640px]:[&>input]:w-full max-[640px]:[&>textarea]:w-full max-[640px]:[&_[data-slot=select-trigger]]:w-full',
  )
}

function ResetControl({ label, onReset, canReset }: ResetControlProps) {
  if (!onReset) return null
  return (
    <span className="flex size-5 items-center justify-center">
      <Button
        type="button"
        variant="ghost"
        onClick={onReset}
        disabled={!canReset}
        aria-label={label}
        tooltip={canReset ? label : undefined}
        className={cn(!canReset && 'pointer-events-none invisible')}
        compact
      >
        <RotateCcw />
      </Button>
    </span>
  )
}

function RowText({
  label,
  labelId,
  labelAccessory,
  description,
  descriptionId,
  reset,
}: RowTextProps) {
  return (
    <div className="min-w-0 flex-1">
      <div className="flex items-center gap-1.5">
        <Label
          id={labelId}
          className={cn(
            'ui-font cursor-default font-normal text-foreground',
            IS_MOBILE ? 'ui-text-base' : 'ui-text-sm',
          )}
        >
          {label}
        </Label>
        {labelAccessory}
        <ResetControl {...reset} />
      </div>
      {description && (
        <div id={descriptionId} className="ui-font ui-text-sm cursor-default text-muted-foreground">
          {description}
        </div>
      )}
    </div>
  )
}

export function SettingRow({
  label,
  labelAccessory,
  description,
  children,
  className,
  onReset,
  canReset = !!onReset,
  resetLabel,
  layout = LAYOUT_INLINE,
  activatesOnTap = true,
}: SettingRowProps) {
  const controlRef = React.useRef<HTMLDivElement>(null)
  const rowId = React.useId()
  const labelId = `${rowId}-label`
  const descriptionId = `${rowId}-description`
  const matchesSearch = useRowSearchMatch(rowId, label, description)
  useControlAria(controlRef, labelId, descriptionId, description)

  if (!matchesSearch) return null

  const reset = { label: resetLabel || `Reset ${label}`, onReset, canReset }
  return (
    <div
      role="presentation"
      data-setting-layout={IS_MOBILE ? layout : undefined}
      className={rowClassName(layout, className)}
      onClick={(event) => activatesOnTap && activateRow(event, controlRef.current)}
    >
      <RowText
        label={label}
        labelId={labelId}
        labelAccessory={labelAccessory}
        description={description}
        descriptionId={descriptionId}
        reset={reset}
      />
      <div ref={controlRef} className={controlClassName(layout)}>
        {children}
      </div>
    </div>
  )
}
