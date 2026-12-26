'use client'

import * as React from 'react'

import type { TEquationElement } from 'platejs'
import type { PlateElementProps } from 'platejs/react'

import { useEquationElement } from '@platejs/math/react'
import { RadicalIcon } from '@phosphor-icons/react'
import { PlateElement, useEditorSelector, useSelected } from 'platejs/react'

import { EQUATION_KATEX_OPTIONS } from '@/components/ui/equation/equation-katex-options'
import { EquationPopoverContent } from '@/components/ui/equation/equation-popover-content'
import { Popover } from '@/components/ui/popover/popover'
import { PopoverTrigger } from '@/components/ui/popover/popover-trigger'
import { cn } from '@/lib/styling/class-names'
import { inlineSuggestionVariants } from '@/lib/styling/suggestion'

const TRIGGER_BASE_CLASS =
  'after:-top-0.5 after:-left-1 after:absolute after:inset-0 after:z-1 after:h-[calc(100%)+4px] after:w-[calc(100%+8px)] after:rounded-sm after:content-[""]'

function useInlineEquationOpen() {
  const selected = useSelected()
  const isCollapsed = useEditorSelector((editor) => editor.api.isCollapsed(), [])
  const [open, setOpen] = React.useState(selected && isCollapsed)

  React.useEffect(() => {
    if (selected && isCollapsed) setOpen(true)
  }, [selected, isCollapsed])

  return { open, selected, setOpen }
}

type TriggerStyle = { isEmpty: boolean; open: boolean; selected: boolean }

function triggerClassName({ isEmpty, open, selected }: TriggerStyle) {
  const isHighlighted = (!isEmpty && open) || selected

  return cn(
    TRIGGER_BASE_CLASS,
    'h-6',
    inlineSuggestionVariants(),
    isHighlighted && 'after:bg-brand/15',
    isEmpty && 'text-muted-foreground after:bg-neutral-500/10',
  )
}

export function InlineEquationElement(props: PlateElementProps<TEquationElement>) {
  const { element } = props
  const katexRef = React.useRef<HTMLDivElement | null>(null)
  const { open, selected, setOpen } = useInlineEquationOpen()
  const isEmpty = element.texExpression.length === 0
  const className = triggerClassName({ isEmpty, open, selected })
  useEquationElement({ element, katexRef, options: EQUATION_KATEX_OPTIONS })

  return (
    <PlateElement
      {...props}
      className={cn('mx-1 inline-block select-none rounded-sm [&_.katex-display]:my-0!')}
    >
      <Popover open={open} onOpenChange={setOpen} modal={false}>
        <PopoverTrigger
          nativeButton={false}
          render={<div className={className} contentEditable={false} />}
        >
          <span ref={katexRef} className={cn(isEmpty && 'hidden', 'font-mono leading-none')} />
          {isEmpty && (
            <span>
              <RadicalIcon className="mr-1 inline-block h-[19px] w-4 py-[1.5px] align-text-bottom" />
              New equation
            </span>
          )}
        </PopoverTrigger>

        <EquationPopoverContent
          className="my-auto"
          open={open}
          placeholder="E = mc^2"
          setOpen={setOpen}
          isInline
        />
      </Popover>

      {props.children}
    </PlateElement>
  )
}
