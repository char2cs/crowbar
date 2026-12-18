'use client'

import * as React from 'react'

import { setCellBackground } from '@platejs/table'
import { TablePlugin } from '@platejs/table/react'
import { EraserIcon } from '@phosphor-icons/react'
import { useEditorRef } from 'platejs/react'

import { buttonVariants } from '@/components/ui/button/button-variants'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown/dropdown-menu'
import { tooltipContentPrimary } from '@/components/ui/tooltip/tooltip'
import { WithTooltip } from '@/components/ui/tooltip/with-tooltip'
import { cn } from '@/lib/styling/class-names'

import { TABLE_CELL_COLORS } from './table-cell-colors'
import { ToolbarButton } from '@/components/ui/toolbar/toolbar-button'
import { ToolbarMenuGroup } from '@/components/ui/toolbar/toolbar-menu-group'

const TOOLTIP_SIDE_OFFSET = 4
const TOOLTIP_DELAY_MS = 700
const SWATCH_CLASS =
  'my-1 flex size-6 items-center justify-center rounded-full border border-muted border-solid p-0 transition-all'

type ColorSwatchProps = {
  isBrightColor: boolean
  name: string
  value: string
  onPick: React.Dispatch<string>
}

function pickColor(
  event: { preventDefault: VoidFunction },
  onPick: React.Dispatch<string>,
  value: string,
) {
  event.preventDefault()
  onPick(value)
}

function ColorSwatch({ isBrightColor, name, value, onPick }: ColorSwatchProps) {
  const swatch = (
    <DropdownMenuItem
      className={cn(
        buttonVariants({ size: 'icon', variant: 'outline' }),
        SWATCH_CLASS,
        !isBrightColor && 'border-transparent text-white',
      )}
      style={{ backgroundColor: value }}
      onClick={(e) => pickColor(e, onPick, value)}
    />
  )

  return (
    <WithTooltip
      trigger={swatch}
      content={name}
      sideOffset={TOOLTIP_SIDE_OFFSET}
      delay={TOOLTIP_DELAY_MS}
      popupClassName={tooltipContentPrimary}
      className="mb-1 capitalize"
    />
  )
}

function usePaintCells(close: VoidFunction) {
  const editor = useEditorRef()

  return (color: string | null) => {
    close()
    const selectedCells = editor.getApi(TablePlugin).table.getSelectedCells() ?? []
    setCellBackground(editor, { color, selectedCells })
  }
}

export function TableCellColorMenu({
  children,
  tooltip,
}: {
  children: React.ReactNode
  tooltip: string
}) {
  const [open, setOpen] = React.useState(false)
  const paint = usePaintCells(() => setOpen(false))

  return (
    <DropdownMenu open={open} onOpenChange={setOpen} modal={false}>
      <DropdownMenuTrigger render={<ToolbarButton tooltip={tooltip} />}>
        {children}
      </DropdownMenuTrigger>

      <DropdownMenuContent align="start">
        <ToolbarMenuGroup label="Colors">
          <div className="grid grid-cols-[repeat(10,1fr)] place-items-center gap-x-1 px-2">
            {TABLE_CELL_COLORS.map((color) => (
              <ColorSwatch key={color.name} {...color} onPick={paint} />
            ))}
          </div>
        </ToolbarMenuGroup>
        <DropdownMenuGroup>
          <DropdownMenuItem className="p-2" onClick={() => paint(null)}>
            <EraserIcon />
            <span>Clear</span>
          </DropdownMenuItem>
        </DropdownMenuGroup>
      </DropdownMenuContent>
    </DropdownMenu>
  )
}
