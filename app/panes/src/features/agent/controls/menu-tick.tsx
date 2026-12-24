import type { ComponentProps } from 'react'
import { CheckIcon } from '@/features/agent/agent-icons'
import { cn } from '@/lib/styling/class-names'

const CHECK_PX = 12

export const MENU_ITEM_CLASS =
  'ui-font ui-text-sm flex w-full items-center gap-2 rounded-lg px-2.5 py-1.5 text-left text-foreground'

export function MenuTick({ shown }: { shown: boolean }) {
  if (shown) return <CheckIcon size={CHECK_PX} className="shrink-0" />
  return <span className="inline-block size-3 shrink-0" />
}

type MenuRowProps = Omit<ComponentProps<'button'>, 'type' | 'className'> & {
  ticked: boolean
  highlighted: boolean
}

function rowBackground(highlighted: boolean, disabled: boolean | undefined): string {
  if (disabled) return 'cursor-not-allowed opacity-50'
  return highlighted ? 'bg-muted' : 'hover:bg-muted'
}

export function MenuRow({ ticked, highlighted, children, ...props }: MenuRowProps) {
  return (
    <button
      {...props}
      type="button"
      className={cn(
        MENU_ITEM_CLASS,
        'transition-colors',
        rowBackground(highlighted, props.disabled),
      )}
    >
      <MenuTick shown={ticked} />
      <span className={cn('min-w-0 flex-1', props.disabled ? 'break-words' : 'truncate')}>
        {children}
      </span>
    </button>
  )
}
