'use client'

import * as React from 'react'
import TextareaAutosize, { type TextareaAutosizeProps } from 'react-textarea-autosize'

import type { TEquationElement } from 'platejs'

import { useEquationInput } from '@platejs/math/react'
import { BlockSelectionPlugin } from '@platejs/selection/react'
import { ArrowElbowDownLeftIcon } from '@phosphor-icons/react'
import { createPrimitiveComponent, useEditorRef, useElement, useReadOnly } from 'platejs/react'

import { Button } from '@/components/ui/button/button'
import { PopoverContent } from '@/components/ui/popover/popover'
import { cn } from '@/lib/styling/class-names'

const EquationInput = createPrimitiveComponent(TextareaAutosize)({
  propsHook: useEquationInput,
})

type EquationPopoverContentProps = {
  isInline: boolean
  open: boolean
  setOpen: React.Dispatch<boolean>
} & TextareaAutosizeProps

type CloseEquationInput = Pick<EquationPopoverContentProps, 'isInline' | 'setOpen'>

function useCloseEquation({ isInline, setOpen }: CloseEquationInput) {
  const editor = useEditorRef()
  const element = useElement<TEquationElement>()

  return () => {
    setOpen(false)

    if (isInline) return editor.tf.select(element, { focus: true, next: true })

    editor.getApi(BlockSelectionPlugin).blockSelection.set(element.id as string)
  }
}

export function EquationPopoverContent({
  className,
  isInline,
  open,
  setOpen,
  ...props
}: EquationPopoverContentProps) {
  const readOnly = useReadOnly()
  const onClose = useCloseEquation({ isInline, setOpen })

  React.useEffect(() => {
    if (isInline && open) setOpen(true)
  }, [isInline, open, setOpen])

  if (readOnly) return null

  return (
    <PopoverContent className="flex gap-2" contentEditable={false}>
      <EquationInput
        className={cn('max-h-[50vh] grow resize-none p-2 text-sm', className)}
        state={{ isInline, open, onClose }}
        autoFocus
        {...props}
      />

      <Button variant="secondary" className="px-3" onClick={onClose}>
        Done <ArrowElbowDownLeftIcon className="size-3.5" />
      </Button>
    </PopoverContent>
  )
}
