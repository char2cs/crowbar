'use client'

import * as React from 'react'

import {
  BLOCK_CONTEXT_MENU_ID,
  BlockMenuPlugin,
  BlockSelectionPlugin,
} from '@platejs/selection/react'
import { KEYS } from 'platejs'
import { useEditorPlugin, useEditorReadOnly } from 'platejs/react'

import { useIsTouchDevice } from '@/hooks/use-is-touch-device'
import { setBlockType } from '@/components/ui/block/transforms'
import { ContextMenu, useContextMenu } from '@/components/ui/context-menu/context-menu'
import { type ContextMenuItem } from '@/lib/interaction/context-menu-item'

type BlockEditor = ReturnType<typeof useEditorPlugin<typeof BlockMenuPlugin>>['editor']
type Align = 'center' | 'left' | 'right'

const NOOP = () => undefined
const OPEN_DELAY_MS = 0

const TURN_INTO_TARGETS = [
  { id: 'turn-into-paragraph', label: 'Paragraph', type: KEYS.p },
  { id: 'turn-into-h1', label: 'Heading 1', type: KEYS.h1 },
  { id: 'turn-into-h2', label: 'Heading 2', type: KEYS.h2 },
  { id: 'turn-into-h3', label: 'Heading 3', type: KEYS.h3 },
  { id: 'turn-into-blockquote', label: 'Blockquote', type: KEYS.blockquote },
]

const ALIGN_TARGETS: { id: string; label: string; align: Align }[] = [
  { id: 'align-left', label: 'Left', align: 'left' },
  { id: 'align-center', label: 'Center', align: 'center' },
  { id: 'align-right', label: 'Right', align: 'right' },
]

const blockSelectionApi = (editor: BlockEditor) =>
  editor.getTransforms(BlockSelectionPlugin).blockSelection

function turnInto(editor: BlockEditor, type: string) {
  editor
    .getApi(BlockSelectionPlugin)
    .blockSelection.getNodes()
    .forEach(([, path]) => setBlockType(editor, type, { at: path }))
}

type TurnIntoTarget = (typeof TURN_INTO_TARGETS)[number]
type AlignTarget = (typeof ALIGN_TARGETS)[number]

const turnIntoItem = (editor: BlockEditor, { id, label, type }: TurnIntoTarget) => ({
  id,
  label,
  onClick: () => turnInto(editor, type),
})

const alignItem = (editor: BlockEditor, { align, id, label }: AlignTarget) => ({
  id,
  label,
  onClick: () => blockSelectionApi(editor).setNodes({ align }),
})

function removeSelected(editor: BlockEditor) {
  blockSelectionApi(editor).removeNodes()
  editor.tf.focus()
}

function blockMenuItems(editor: BlockEditor): ContextMenuItem[] {
  const selection = blockSelectionApi(editor)

  return [
    { id: 'delete', label: 'Delete', onClick: () => removeSelected(editor) },
    { id: 'duplicate', label: 'Duplicate', onClick: () => selection.duplicate() },
    {
      id: 'turn-into',
      label: 'Turn into',
      onClick: NOOP,
      items: TURN_INTO_TARGETS.map((target) => turnIntoItem(editor, target)),
    },
    { id: 'sep-1', label: '', separator: true, onClick: NOOP },
    { id: 'indent', label: 'Indent', onClick: () => selection.setIndent(1) },
    { id: 'outdent', label: 'Outdent', onClick: () => selection.setIndent(-1) },
    {
      id: 'align',
      label: 'Align',
      onClick: NOOP,
      items: ALIGN_TARGETS.map((target) => alignItem(editor, target)),
    },
  ]
}

function isMenuDisabled(event: React.MouseEvent, { readOnly }: { readOnly: boolean }) {
  const { dataset } = event.target as HTMLElement
  const isEditorSurface = dataset?.slateEditor === 'true'
  const optedOut = dataset?.plateOpenContextMenu === 'false'

  return isEditorSurface || readOnly || optedOut
}

export function BlockContextMenu({ children }: { children: React.ReactNode }) {
  const { api, editor } = useEditorPlugin(BlockMenuPlugin)
  const isTouch = useIsTouchDevice()
  const readOnly = useEditorReadOnly()
  const menu = useContextMenu()
  const { openAt, close } = menu

  const handleClose = React.useCallback(() => {
    close()
    api.blockMenu.hide()
    editor.getApi(BlockSelectionPlugin).blockSelection.focus()
  }, [close, api, editor])

  const handleContextMenu = (event: React.MouseEvent) => {
    event.preventDefault()
    if (isMenuDisabled(event, { readOnly })) return

    setTimeout(() => showMenu({ x: event.clientX, y: event.clientY }), OPEN_DELAY_MS)
  }

  const showMenu = (position: { x: number; y: number }) => {
    api.blockMenu.show(BLOCK_CONTEXT_MENU_ID, position)
    openAt(position)
  }

  if (isTouch) return children

  return (
    <div className="w-full" onContextMenu={handleContextMenu}>
      {children}
      <ContextMenu
        isOpen={menu.isOpen}
        position={menu.position}
        items={blockMenuItems(editor)}
        onClose={handleClose}
      />
    </div>
  )
}
