import type { ComponentProps, ReactNode } from 'react'
import { MENU_ITEM_CLASS, MenuTick } from '@/features/agent/controls/menu-tick'
import { cn } from '@/lib/styling/class-names'

type MenuRowProps = Omit<ComponentProps<'button'>, 'type' | 'className'> & {
  ticked: boolean
  highlighted: boolean
  glyph?: ReactNode
}

type RowState = Pick<MenuRowProps, 'highlighted' | 'disabled'>

function rowBackground({ highlighted, disabled }: RowState): string {
  if (disabled) return 'cursor-not-allowed opacity-50'
  return highlighted ? 'bg-muted' : 'hover:bg-muted'
}

export function MenuRow(row: MenuRowProps) {
  const { ticked, highlighted, glyph, children, ...props } = row
  return (
    <button
      {...props}
      type="button"
      className={cn(
        MENU_ITEM_CLASS,
        'transition-colors',
        rowBackground({ highlighted, disabled: props.disabled }),
      )}
    >
      {glyph ?? <MenuTick shown={ticked} />}
      <span className={cn('min-w-0 flex-1', props.disabled ? 'break-words' : 'truncate')}>
        {children}
      </span>
    </button>
  )
}
