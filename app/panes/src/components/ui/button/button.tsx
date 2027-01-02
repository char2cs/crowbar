'use client'

import { mergeProps } from '@base-ui/react/merge-props'
import { useRender } from '@base-ui/react/use-render'
import type * as React from 'react'
import { cn } from '@/lib/styling/class-names'
import { buttonVariants } from '@/components/ui/button/button-variants'
import type { ButtonProps } from '@/components/ui/button/button-props'
import Keybinding from '@/components/ui/decoration/keybinding'
import { Spinner } from '@/components/ui/spinner/spinner'
import { WithTooltip } from '@/components/ui/tooltip/with-tooltip'

const BUTTON = 'button'
const TOP = 'top'

type ButtonContentProps = { children: React.ReactNode; loading: boolean }

function ButtonContent({ children, loading }: ButtonContentProps) {
  return (
    <>
      {children}
      {loading && (
        <span className="pointer-events-none absolute flex" data-slot="button-loading-indicator">
          <Spinner />
        </span>
      )}
    </>
  )
}

type ButtonTooltipProps = {
  button: React.ReactElement
  shortcut: string | undefined
  side: NonNullable<ButtonProps['tooltipSide']>
  tooltip: string
}

function ButtonTooltip({ button, shortcut, side, tooltip }: ButtonTooltipProps) {
  const content = (
    <>
      {tooltip}
      {shortcut && <Keybinding binding={shortcut} />}
    </>
  )

  return (
    <WithTooltip
      trigger={button}
      side={side}
      className={cn(shortcut && 'flex items-center gap-2')}
      content={content}
    />
  )
}

export function Button({
  className,
  variant,
  size,
  pill = false,
  render,
  children,
  loading = false,
  disabled: disabledProp,
  active,
  compact: _compact,
  tooltip,
  shortcut,
  tooltipSide = TOP,
  commandId: _commandId,
  ...props
}: ButtonProps): React.ReactElement {
  const type: typeof BUTTON | undefined = render ? undefined : BUTTON
  const defaultProps = {
    children: <ButtonContent loading={loading}>{children}</ButtonContent>,
    className: cn(
      buttonVariants({ className, size, variant }),
      pill && 'rounded-full before:rounded-full',
      active && 'bg-accent/20',
    ),
    'aria-disabled': loading || undefined,
    'data-loading': loading ? '' : undefined,
    'data-slot': BUTTON,
    disabled: Boolean(loading || disabledProp),
    type,
  }
  const button = useRender({
    defaultTagName: BUTTON,
    props: mergeProps<typeof BUTTON>(defaultProps, props),
    render,
  })

  if (!tooltip) return button

  return <ButtonTooltip button={button} shortcut={shortcut} side={tooltipSide} tooltip={tooltip} />
}
