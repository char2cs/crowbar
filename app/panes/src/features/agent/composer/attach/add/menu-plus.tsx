import {
  Fragment,
  useRef,
  useState,
  type ComponentProps,
  type MouseEvent,
  type RefObject,
} from 'react'
import type { BaseUIEvent } from '@base-ui/react/types'
import { Button } from '@/components/ui/button/button'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown/dropdown-menu'
import { PlusIcon } from '@/features/agent/agent-icons'
import { ITEM_ICON_PX } from '@/features/agent/composer/attach/picker/message-items'
import type { PlusItem } from '@/features/agent/composer/attach/picker/plus-item'
import { MENU_LABEL } from '@/features/agent/composer/attach/picker/plus-menu'

const MENU_OFFSET_PX = 8

interface PlusMenuItemProps {
  item: PlusItem
  onPick: (item: PlusItem, event: BaseUIEvent<MouseEvent>) => void
}

function PlusMenuItem({ item, onPick }: PlusMenuItemProps) {
  return (
    <Fragment>
      {item.divider && <DropdownMenuSeparator className="plus-rule" />}
      <DropdownMenuItem
        className="plus-item"
        disabled={item.disabled}
        onClick={(event) => onPick(item, event)}
      >
        {item.icon}
        <span className="plus-label">{item.label}</span>
        {item.hint && <span className="plus-hint">{item.hint}</span>}
      </DropdownMenuItem>
    </Fragment>
  )
}

export const PLUS_TRIGGER = {
  className: 'plusbtn rounded-full',
  'aria-label': MENU_LABEL,
  title: MENU_LABEL,
}

function keepKeyboard(
  event: BaseUIEvent<MouseEvent>,
  took: RefObject<boolean>,
  close: () => void,
): void {
  took.current = true
  event.preventBaseUIHandler()
  close()
}

export function MenuPlus({ items, disabled }: { items: PlusItem[]; disabled?: boolean }) {
  const [open, setOpen] = useState(false)
  const took = useRef(false)
  const onOpenChange: ComponentProps<typeof DropdownMenu>['onOpenChange'] = (next) => {
    took.current &&= !next
    setOpen(next)
  }
  const onPick = (item: PlusItem, event: BaseUIEvent<MouseEvent>) => {
    if (item.takesKeyboard) keepKeyboard(event, took, () => setOpen(false))
    item.run()
  }
  return (
    <DropdownMenu open={open} onOpenChange={onOpenChange}>
      <DropdownMenuTrigger
        render={<Button variant="ghost" size="icon-xs" />}
        disabled={disabled}
        {...PLUS_TRIGGER}
        data-open={open || undefined}
      >
        <PlusIcon size={ITEM_ICON_PX} />
      </DropdownMenuTrigger>
      <DropdownMenuContent
        align="end"
        side="top"
        sideOffset={MENU_OFFSET_PX}
        className="plus-menu"
        finalFocus={() => !took.current}
      >
        {items.map((item) => (
          <PlusMenuItem key={item.id} item={item} onPick={onPick} />
        ))}
      </DropdownMenuContent>
    </DropdownMenu>
  )
}
