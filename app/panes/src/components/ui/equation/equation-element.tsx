'use client'

import * as React from 'react'

import type { TEquationElement } from 'platejs'
import type { PlateElementProps } from 'platejs/react'

import { useEquationElement } from '@platejs/math/react'
import { RadicalIcon } from '@phosphor-icons/react'
import { PlateElement, useSelected } from 'platejs/react'

import { EQUATION_KATEX_OPTIONS } from '@/components/ui/equation/equation-katex-options'
import { EquationPopoverContent } from '@/components/ui/equation/equation-popover-content'
import { Popover } from '@/components/ui/popover/popover'
import { PopoverTrigger } from '@/components/ui/popover/popover-trigger'
import { cn } from '@/lib/styling/class-names'

const PLACEHOLDER =
  'f(x) = \\begin{cases}\n  x^2, &\\quad x > 0 \\\\\n  0, &\\quad x = 0 \\\\\n  -x^2, &\\quad x < 0\n\\end{cases}'

type EquationElementProps = PlateElementProps<TEquationElement> & {
  lineBreakBadge?: React.ReactNode
}

function EquationPreview({ isEmpty, katexRef }: EquationPreviewProps) {
  if (!isEmpty) return <span ref={katexRef} />

  return (
    <div className="flex h-7 w-full items-center gap-2 whitespace-nowrap text-muted-foreground text-sm">
      <RadicalIcon className="size-6 text-muted-foreground/80" />
      <div>Add a Tex equation</div>
    </div>
  )
}

type EquationPreviewProps = {
  isEmpty: boolean
  katexRef: React.RefObject<HTMLDivElement | null>
}

function equationTrigger({
  isEmpty,
  selected,
  texExpression,
}: {
  isEmpty: boolean
  selected: boolean
  texExpression: string
}) {
  const className = cn(
    'group flex cursor-pointer select-none items-center justify-center rounded-sm hover:bg-primary/10 data-[selected=true]:bg-primary/10',
    isEmpty ? 'bg-muted p-3 pr-9' : 'px-2 py-1',
  )
  return (
    <div
      className={className}
      data-selected={selected}
      contentEditable={false}
      role="button"
      aria-label={isEmpty ? 'Add a Tex equation' : `Equation ${texExpression}`}
    />
  )
}

export function EquationElement(props: EquationElementProps) {
  const selected = useSelected()
  const [open, setOpen] = React.useState(selected)
  const katexRef = React.useRef<HTMLDivElement | null>(null)
  const isEmpty = props.element.texExpression.length === 0
  const trigger = equationTrigger({ isEmpty, selected, texExpression: props.element.texExpression })

  useEquationElement({ element: props.element, katexRef, options: EQUATION_KATEX_OPTIONS })

  return (
    <PlateElement className="my-1" {...props}>
      <Popover open={open} onOpenChange={setOpen} modal={false}>
        <PopoverTrigger nativeButton={false} render={trigger}>
          <EquationPreview isEmpty={isEmpty} katexRef={katexRef} />
          {props.lineBreakBadge}
        </PopoverTrigger>

        <EquationPopoverContent
          open={open}
          placeholder={PLACEHOLDER}
          isInline={false}
          setOpen={setOpen}
        />
      </Popover>

      {props.children}
    </PlateElement>
  )
}
