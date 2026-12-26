import '@/features/file-explorer/styles/file-explorer-tree.css'
import type React from 'react'
import {
  ROW_GLYPH_BOX,
  ROW_HAS_VIEW_IDLE,
  ROW_INACTIVE,
  ROW_INDENT_STEP,
  ROW_NEST_TARGET,
  ROW_SHAPE,
} from '@/components/sidebar/workspace-row-base'
import { cn } from '@/lib/styling/class-names'
import { SIDEBAR_FILE_ROW_HEIGHT } from '@/components/sidebar/row/sidebar-file-row-height'

export const SIDEBAR_FILE_ROW_ICON_SIZE = 14
export const SIDEBAR_FILE_ROW_BASE_INDENT = 6
const CONTROL_SLOT = 22

type SidebarFileRowProps = Omit<React.ComponentProps<'button'>, 'children'> & {
  depth?: number
  indentSize?: number
  baseIndent?: number
  height?: number
  selected?: boolean
  dropTarget?: boolean
  leading?: React.ReactNode
  control?: React.ReactNode
  icon?: React.ReactNode
  label?: React.ReactNode
  labelClassName?: string
  badge?: React.ReactNode
  detail?: React.ReactNode
  trailing?: React.ReactNode
  editor?: React.ReactNode
  guides?: React.ReactNode
  containerClassName?: string
}

function ControlSlot({ indent, children }: { indent: number; children: React.ReactNode }) {
  return (
    <span className="absolute inset-y-0 z-3 flex items-center" style={{ left: indent }}>
      <span className={ROW_GLYPH_BOX}>{children}</span>
    </span>
  )
}

function IconColumn({ icon }: { icon: React.ReactNode }) {
  if (icon === undefined) return null
  return <span className={cn(ROW_GLYPH_BOX, 'file-tree-glyph')}>{icon}</span>
}

type RowTailProps = Pick<
  SidebarFileRowProps,
  'label' | 'labelClassName' | 'badge' | 'detail' | 'trailing'
>

function RowTail({ label, labelClassName, badge, detail, trailing }: RowTailProps) {
  return (
    <>
      <span dir="auto" className={cn('min-w-0 truncate', labelClassName)}>
        {label}
      </span>
      {badge}
      {Boolean(detail) && (
        <span dir="auto" className="min-w-0 truncate text-muted-foreground">
          {detail}
        </span>
      )}
      {Boolean(trailing) && (
        <span className="ml-auto flex shrink-0 items-center gap-1.5 pl-1.5">{trailing}</span>
      )}
    </>
  )
}

interface RowClassInput {
  dropTarget: boolean
  selected: boolean
  editing: boolean
  className?: string
}

function rowClassNameOf({ dropTarget, selected, editing, className }: RowClassInput): string {
  return cn(
    ROW_SHAPE,
    'file-tree-row w-full whitespace-nowrap text-left',
    dropTarget ? ROW_NEST_TARGET : ROW_INACTIVE,
    selected && !dropTarget && ROW_HAS_VIEW_IDLE,
    editing && 'cursor-default',
    className,
  )
}

export function SidebarFileRow({
  depth = 0,
  indentSize = ROW_INDENT_STEP,
  baseIndent = SIDEBAR_FILE_ROW_BASE_INDENT,
  height = SIDEBAR_FILE_ROW_HEIGHT,
  selected = false,
  dropTarget = false,
  leading,
  control,
  icon,
  label,
  labelClassName,
  badge,
  detail,
  trailing,
  editor,
  guides,
  containerClassName,
  className,
  style,
  ...buttonProps
}: SidebarFileRowProps) {
  const editing = editor !== undefined
  const rowClassName = rowClassNameOf({ dropTarget, selected, editing, className })
  const indent = baseIndent + depth * indentSize
  const hasControl = control !== undefined
  const paddingLeft = indent + (hasControl ? CONTROL_SLOT : 0)
  const rowStyle = { height, paddingLeft, ...style }
  const tail = { label, labelClassName, badge, detail, trailing }

  return (
    <div className={cn('file-tree-item w-full', containerClassName)} data-depth={depth}>
      {guides}
      {hasControl && <ControlSlot indent={indent}>{control}</ControlSlot>}
      {editing ? (
        <div className={rowClassName} style={rowStyle}>
          {leading}
          <IconColumn icon={icon} />
          {editor}
        </div>
      ) : (
        <button type="button" className={rowClassName} style={rowStyle} {...buttonProps}>
          {leading}
          <IconColumn icon={icon} />
          <RowTail {...tail} />
        </button>
      )}
    </div>
  )
}
