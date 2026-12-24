import { Fragment, type KeyboardEvent, type MouseEvent, type PointerEvent } from 'react'
import {
  ChatsCircle,
  Folder,
  GitBranch,
  GitMerge,
  GitPullRequest,
  Lock,
  LockOpen,
  Star,
  Warning,
  type Icon,
} from '@phosphor-icons/react'
import { cn } from '@/lib/styling/class-names'
import { FlickerSpinner } from '@/components/ui/spinner/flicker-spinner'
import {
  ROW_BASE,
  ROW_GLYPH_BOX,
  ROW_HAS_VIEW_IDLE,
  ROW_INACTIVE,
  ROW_INDENT_TRANSITION,
  ROW_NEST_TARGET,
  ROW_SUBLABEL,
} from '@/components/sidebar/workspace-row-base'
import type { SidebarRow as SidebarRowType } from '@/components/sidebar/sidebar-row'
import { rowBoxStyle, rowGlyphStyle, useRowMetrics } from '@/components/sidebar/row/row-metrics'

type RowTabKind = 'tab' | 'tab-member'

interface SidebarRowProps {
  row: SidebarRowType
  onOpen: (id: string) => void
  dragProps?: Record<string, string | undefined>
  isDragging?: boolean
  isNestTarget?: boolean
  onPointerDownDrag?: (e: PointerEvent) => void
  hasViewIdle?: boolean
  folded?: boolean
  tab?: RowTabKind
}

function rowClassName({
  isNestTarget,
  hasViewIdle,
  hasView,
  isDragging,
}: Pick<SidebarRowProps, 'isNestTarget' | 'hasViewIdle' | 'isDragging'> & {
  hasView: boolean
}) {
  return cn(
    ROW_BASE,
    isNestTarget ? ROW_NEST_TARGET : ROW_INACTIVE,
    !isNestTarget && hasViewIdle && hasView && ROW_HAS_VIEW_IDLE,
    isDragging && 'opacity-40',
    'group mx-0 my-0 h-8 px-1',
  )
}

function isActivation(e: KeyboardEvent<HTMLDivElement>) {
  return e.target === e.currentTarget && (e.key === 'Enter' || e.key === ' ')
}

type RowBadge = NonNullable<SidebarRowType['badges']>[number]
type RowTone = RowBadge['tone']

const GLYPH_SIZE = 'size-4'

const NAMED_GLYPHS: Record<string, Icon> = {
  'git-branch': GitBranch,
  'git-merge': GitMerge,
  'git-pull-request': GitPullRequest,
  lock: Lock,
  'lock-fill': Lock,
  'lock-open': LockOpen,
  star: Star,
  warning: Warning,
}

const TONE_CLASS: Record<RowTone, string> = {
  neutral: 'text-foreground',
  muted: 'text-muted-foreground',
  positive: 'text-git-added',
  negative: 'text-git-deleted',
  warning: 'text-warning',
  accent: 'text-info',
}

function NamedGlyph({ name, className }: { name: string; className: string }) {
  const Glyph = NAMED_GLYPHS[name]
  if (!Glyph) return null
  const weight = name.endsWith('-fill') ? 'fill' : 'regular'
  return <Glyph data-testid={`row-glyph-${name}`} className={className} weight={weight} />
}

function RowMarkGlyph({ row }: { row: SidebarRowType }) {
  const lead = row.badges?.find((badge) => badge.lead)?.icon
  if (lead && NAMED_GLYPHS[lead]) return <NamedGlyph name={lead} className={GLYPH_SIZE} />
  const { mark } = row
  if (mark?.kind === 'image') {
    return <img src={mark.value} alt="" className={cn(GLYPH_SIZE, 'rounded-sm')} />
  }
  if (mark?.kind === 'emoji') return <span>{mark.value}</span>
  if (mark && NAMED_GLYPHS[mark.value]) {
    return <NamedGlyph name={mark.value} className={GLYPH_SIZE} />
  }
  const Glyph = row.kind === 'folder' ? Folder : ChatsCircle
  return <Glyph className={GLYPH_SIZE} weight="regular" />
}

function RowGlyph({ row, tab }: { row: SidebarRowType; tab?: RowTabKind }) {
  const metrics = useRowMetrics()
  if (tab === 'tab-member' && !row.working) return null
  return (
    <span className={ROW_GLYPH_BOX} style={rowGlyphStyle(metrics)}>
      {row.working ? (
        <FlickerSpinner className="size-3.5" />
      ) : (
        <span aria-hidden="true" className="contents">
          <RowMarkGlyph row={row} />
        </span>
      )}
    </span>
  )
}

function secondLineOf(row: SidebarRowType, tab: RowTabKind | undefined) {
  if (tab || row.badges?.some((badge) => badge.lead)) return undefined
  return row.subtitle?.[0]?.text === row.label ? undefined : row.subtitle
}

function RowSecondLine({ segments }: { segments: NonNullable<SidebarRowType['subtitle']> }) {
  return (
    <span className={ROW_SUBLABEL}>
      {segments.map((segment, at) => (
        <Fragment key={`${segment.tone}:${segment.text}`}>
          {at > 0 && ' '}
          <span className={cn(TONE_CLASS[segment.tone], !segment.mono && 'font-sans')}>
            {segment.text}
          </span>
        </Fragment>
      ))}
    </span>
  )
}

function RowBadgeMark({ badge }: { badge: RowBadge }) {
  return (
    <span
      role={badge.tooltip ? 'img' : undefined}
      aria-label={badge.tooltip}
      className={cn('inline-flex shrink-0 items-center gap-0.5 text-xs', TONE_CLASS[badge.tone])}
    >
      {badge.icon && <NamedGlyph name={badge.icon} className="size-3.5" />}
      {badge.text}
    </span>
  )
}

function RowLabel({
  row,
  hasViewIdle,
  tab,
}: {
  row: SidebarRowType
  hasViewIdle?: boolean
  tab?: RowTabKind
}) {
  const segments = secondLineOf(row, tab)
  const title = (
    <>
      {row.label}
      {row.failure && <span className="ml-1.5 text-xs text-destructive">{row.failure}</span>}
    </>
  )
  return (
    <span
      data-sidebar-row-label=""
      dir={segments ? undefined : 'auto'}
      className={cn(
        'min-w-0 flex-1 text-left',
        segments ? 'flex flex-col justify-center' : 'truncate',
        !segments && !tab && row.mono && 'font-mono',
        row.labelProvisional && 'italic',
        row.hasView && !hasViewIdle && 'text-muted-foreground',
      )}
    >
      {segments ? (
        <>
          <span dir="auto" className="truncate text-left text-[0.85em] leading-tight">
            {title}
          </span>
          <RowSecondLine segments={segments} />
        </>
      ) : (
        title
      )}
    </span>
  )
}

export function SidebarRow({
  row,
  onOpen,
  dragProps,
  isDragging,
  isNestTarget,
  onPointerDownDrag,
  hasViewIdle,
  folded,
  tab,
}: SidebarRowProps) {
  const metrics = useRowMetrics()
  const handleClick = (e: MouseEvent<HTMLDivElement>) => {
    e.currentTarget.blur()
    onOpen(row.id)
  }
  const handleKeyDown = (e: KeyboardEvent<HTMLDivElement>) => {
    if (!isActivation(e)) return
    e.preventDefault()
    onOpen(row.id)
  }
  return (
    <div className={ROW_INDENT_TRANSITION}>
      <div
        role={tab ? 'tab' : 'button'}
        aria-selected={tab ? !row.hasView : undefined}
        aria-expanded={folded === undefined ? undefined : !folded}
        aria-label={row.label}
        tabIndex={0}
        data-sidebar-row-id={row.id}
        style={rowBoxStyle(metrics)}
        {...dragProps}
        className={rowClassName({ isNestTarget, hasViewIdle, hasView: row.hasView, isDragging })}
        onClick={handleClick}
        onPointerDown={onPointerDownDrag}
        onKeyDown={handleKeyDown}
      >
        <RowGlyph row={row} tab={tab} />
        <RowLabel row={row} hasViewIdle={hasViewIdle} tab={tab} />
        {row.badges?.flatMap((badge) =>
          badge.lead
            ? []
            : [<RowBadgeMark key={`${badge.icon}:${badge.text}:${badge.tooltip}`} badge={badge} />],
        )}
      </div>
    </div>
  )
}
