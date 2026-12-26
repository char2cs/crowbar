'use client'

import * as React from 'react'

import { Toggle } from '@base-ui/react/toggle'
import { Toolbar as ToolbarPrimitive } from '@base-ui/react/toolbar'
import { type VariantProps, cva } from 'class-variance-authority'
import { CaretDownIcon } from '@phosphor-icons/react'

import { tooltipContentPrimary } from '@/components/ui/tooltip/tooltip'
import { WithTooltip } from '@/components/ui/tooltip/with-tooltip'
import { cn } from '@/lib/styling/class-names'

const DEFAULT = 'default'
const TOOLTIP_SIDE_OFFSET = 4

const toolbarButtonVariants = cva(
  "inline-flex cursor-pointer items-center justify-center gap-2 whitespace-nowrap rounded-md font-medium text-sm outline-none transition-[color,box-shadow] hover:bg-muted hover:text-muted-foreground focus-visible:border-ring focus-visible:ring-[3px] focus-visible:ring-ring/50 disabled:pointer-events-none disabled:opacity-50 data-pressed:bg-accent data-pressed:text-accent-foreground aria-invalid:border-destructive aria-invalid:ring-destructive/20 dark:aria-invalid:ring-destructive/40 [&_svg:not([class*='size-'])]:size-4 [&_svg]:pointer-events-none [&_svg]:shrink-0",
  {
    defaultVariants: {
      size: DEFAULT,
      variant: DEFAULT,
    },
    variants: {
      size: {
        [DEFAULT]: 'h-9 min-w-9 px-2',
        lg: 'h-10 min-w-10 px-2.5',
        sm: 'h-8 min-w-8 px-1.5',
      },
      variant: {
        [DEFAULT]: 'bg-transparent',
        outline:
          'border border-input bg-transparent shadow-xs hover:bg-accent hover:text-accent-foreground',
      },
    },
  },
)

type ToolbarButtonProps = {
  isDropdown?: boolean
  pressed?: boolean
} & Omit<React.ComponentProps<'button'>, 'value'> &
  VariantProps<typeof toolbarButtonVariants>

type TooltipProps<T extends React.ElementType> = {
  tooltip?: React.ReactNode
} & React.ComponentProps<T>

function withTooltip<T extends React.ElementType>(Component: T) {
  return function ExtendComponent({ tooltip, ...props }: TooltipProps<T>) {
    const component = <Component {...(props as React.ComponentProps<T>)} />

    if (!tooltip) return component

    return (
      <WithTooltip
        trigger={component}
        content={tooltip}
        sideOffset={TOOLTIP_SIDE_OFFSET}
        popupClassName={tooltipContentPrimary}
      />
    )
  }
}

function DropdownContent({ children }: { children: React.ReactNode }) {
  return (
    <>
      <div className="flex flex-1 items-center gap-2 whitespace-nowrap">{children}</div>
      <div>
        <CaretDownIcon className="size-3.5 text-muted-foreground" data-icon />
      </div>
    </>
  )
}

function dropdownPadding(pressed: boolean | undefined) {
  return pressed === undefined ? 'pr-1' : 'justify-between gap-1 pr-1'
}

export const ToolbarButton = withTooltip(function ToolbarButton({
  children,
  className,
  isDropdown,
  pressed,
  size = 'sm',
  variant,
  ...props
}: ToolbarButtonProps) {
  const isToggle = typeof pressed === 'boolean'
  const content = isDropdown ? <DropdownContent>{children}</DropdownContent> : children
  const buttonClassName = cn(
    toolbarButtonVariants({ size, variant }),
    isDropdown && dropdownPadding(pressed),
    className,
  )

  return (
    <ToolbarPrimitive.Button
      className={buttonClassName}
      render={isToggle ? <Toggle pressed={pressed} /> : undefined}
      {...props}
    >
      {isToggle ? content : children}
    </ToolbarPrimitive.Button>
  )
})
