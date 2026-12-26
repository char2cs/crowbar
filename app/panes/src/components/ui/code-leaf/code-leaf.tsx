'use client'

import type { TText } from 'platejs'
import type { PlateEditor, PlateLeafProps } from 'platejs/react'

import { PlateLeaf, useEditorSelector } from 'platejs/react'
import { CODE_LEAF_CLASS } from '@/components/ui/code-leaf/code-leaf-static'

function caretOnEdgeOf(editor: PlateEditor, text: TText) {
  const focus = editor.selection?.focus
  if (!focus || !editor.api.isCollapsed()) return false
  if (editor.api.node(focus.path)?.[0] !== text) return false
  return focus.offset === 0 || focus.offset === text.text.length
}

export function CodeLeaf(props: PlateLeafProps) {
  const caretOnEdge = useEditorSelector((editor) => caretOnEdgeOf(editor, props.text), [props.text])
  return (
    <PlateLeaf {...props} as="code" inset={caretOnEdge} className={CODE_LEAF_CLASS}>
      {props.children}
    </PlateLeaf>
  )
}
