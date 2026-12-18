import { CaretDownIcon } from '@phosphor-icons/react'
import { type RefObject, useEffect, useLayoutEffect, useState } from 'react'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown/dropdown-menu'
import { WithTooltip } from '@/components/ui/tooltip/with-tooltip'
import { cn } from '@/lib/styling/class-names'

interface TabOverflowMenuProps {
  scrollRef: RefObject<HTMLDivElement | null>
  tabs: readonly { id: string; name: string }[]
  activeId: string | null
  onSelect: (id: string) => void
}

function overflows(el: HTMLElement | null): boolean {
  return !!el && el.scrollWidth > el.clientWidth + 1
}

function useOverflowHidden(
  scrollRef: RefObject<HTMLDivElement | null>,
  tabs: TabOverflowMenuProps['tabs'],
) {
  const [hidden, setHidden] = useState(false)

  useLayoutEffect(() => {
    setHidden(overflows(scrollRef.current))
  }, [scrollRef, tabs])

  useEffect(() => {
    const el = scrollRef.current
    if (!el) return
    const observer = new ResizeObserver(() => setHidden(overflows(el)))
    observer.observe(el)
    return () => observer.disconnect()
  }, [scrollRef])

  return hidden
}

function OverflowTrigger() {
  return (
    <WithTooltip
      content="More tabs"
      trigger={
        <DropdownMenuTrigger
          aria-label="More tabs"
          className="inline-flex size-6 shrink-0 items-center justify-center rounded-sm text-muted-foreground outline-none hover:bg-sidebar-element-hover focus-visible:ring-2 focus-visible:ring-ring"
        >
          <CaretDownIcon className="size-3.5" />
        </DropdownMenuTrigger>
      }
    />
  )
}

export function TabOverflowMenu({ scrollRef, tabs, activeId, onSelect }: TabOverflowMenuProps) {
  const hidden = useOverflowHidden(scrollRef, tabs)
  if (!hidden) return null

  return (
    <DropdownMenu>
      <OverflowTrigger />
      <DropdownMenuContent align="end" className="w-auto max-w-80">
        {tabs.map((tab) => (
          <DropdownMenuItem
            key={tab.id}
            onClick={() => onSelect(tab.id)}
            className={cn('truncate', tab.id === activeId && 'font-semibold')}
          >
            {tab.name}
          </DropdownMenuItem>
        ))}
      </DropdownMenuContent>
    </DropdownMenu>
  )
}
