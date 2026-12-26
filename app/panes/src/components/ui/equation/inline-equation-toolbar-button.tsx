'use client'

import type * as React from 'react'

import { insertInlineEquation } from '@platejs/math'
import { RadicalIcon } from '@phosphor-icons/react'
import { useEditorRef } from 'platejs/react'

import { ToolbarButton } from '../toolbar/toolbar-button'

export function InlineEquationToolbarButton(props: React.ComponentProps<typeof ToolbarButton>) {
  const editor = useEditorRef()
  const insertEquation = () => insertInlineEquation(editor)

  return (
    <ToolbarButton {...props} onClick={insertEquation} tooltip="Mark as equation">
      <RadicalIcon />
    </ToolbarButton>
  )
}
