import { useCallback, useContext, useId } from 'react'
import {
  type DragMoveEvent,
  type UniqueIdentifier,
  useDraggable,
  useDroppable,
} from '@dnd-kit/core'
import { type Path, PathApi, type TElement } from 'platejs'
import { type PlateEditor, useComposedRef, useEditorRef } from 'platejs/react'
import type { AttachmentDndData } from '@/features/agent/composer/plate/drag/attachment-dnd-data'
import type { AttachmentHandleProps } from '@/features/agent/composer/plate/drag/attachment-handle-props'
import type { AttachmentMove } from '@/features/agent/composer/plate/move/attachment-move'
import {
  AttachmentDropTargetContext,
  type AttachmentDropTarget,
} from '@/features/agent/composer/plate/drag/attachment-drop-target'
import { DROP_LINE, type DropLine } from '@/features/agent/composer/plate/move/drop-line'

function canDropAttachmentNode(dragPath: Path, dropPath: Path): boolean {
  return PathApi.equals(PathApi.parent(dragPath), PathApi.parent(dropPath))
}

function lineDropPath(line: DropLine, hoveredPath: Path): Path {
  if (line === DROP_LINE.bottom) return hoveredPath
  return [...hoveredPath.slice(0, -1), (hoveredPath.at(-1) ?? 0) - 1]
}

function dropsInPlace(line: DropLine, dragPath: Path, dropPath: Path): boolean {
  const neighbour = line === DROP_LINE.bottom ? PathApi.next(dropPath) : dropPath
  return PathApi.equals(dragPath, neighbour)
}

function attachmentDropMove(
  drag: AttachmentDndData,
  drop: AttachmentDndData,
  line: DropLine,
): AttachmentMove | null {
  if (drag.editor !== drop.editor || drag.element === drop.element) return null
  const dragPath = drag.editor.api.findPath(drag.element)
  const hoveredPath = drop.editor.api.findPath(drop.element)
  if (!dragPath || !hoveredPath) return null
  if (!canDropAttachmentNode(dragPath, hoveredPath)) return null
  const dropPath = lineDropPath(line, hoveredPath)
  if (dropsInPlace(line, dragPath, dropPath)) return null
  const sameParentAfter =
    PathApi.isBefore(dragPath, dropPath) && PathApi.isSibling(dragPath, dropPath)
  return { at: dragPath, to: sameParentAfter ? dropPath : PathApi.next(dropPath) }
}

type DragEventLike = Pick<DragMoveEvent, 'active' | 'over' | 'activatorEvent' | 'delta'>

function pointerY({ activatorEvent, delta }: DragEventLike): number | undefined {
  const start = activatorEvent as Partial<PointerEvent> | null
  return typeof start?.clientY === 'number' ? start.clientY + delta.y : undefined
}

export function resolveAttachmentDrop(
  event: DragEventLike,
): { target: AttachmentDropTarget; drag: AttachmentDndData; move: AttachmentMove } | null {
  const { active, over } = event
  const drag = active.data.current as AttachmentDndData | undefined
  const drop = over?.data.current as AttachmentDndData | undefined
  const y = pointerY(event)
  if (!over || y === undefined) return null
  if (!drag?.editor || !drop?.editor) return null
  const upperHalf = y < over.rect.top + over.rect.height / 2
  const line: DropLine = upperHalf ? DROP_LINE.top : DROP_LINE.bottom
  const move = attachmentDropMove(drag, drop, line)
  return move && { target: { id: over.id, line }, drag, move }
}

export function applyAttachmentDrop({ editor, element }: AttachmentDndData, move: AttachmentMove) {
  editor.tf.select(element)
  editor.tf.moveNodes(move)
}

function useDropLine(id: UniqueIdentifier): DropLine | undefined {
  const target = useContext(AttachmentDropTargetContext)
  return target?.id === id ? target.line : undefined
}

function resolveDraggableBlockElement(editor: PlateEditor, element: TElement): TElement {
  const path = editor.api.findPath(element)
  if (!path) return element
  const ancestor = editor.api.above<TElement>({
    at: path,
    match: (n) => editor.api.isBlock(n),
    mode: 'highest',
  })
  return ancestor ? ancestor[0] : element
}

export function useAttachmentDraggable(element: TElement) {
  const editor = useEditorRef()
  const blockElement = resolveDraggableBlockElement(editor, element)
  const id = useId()
  const data: AttachmentDndData = { editor, element: blockElement }
  const draggable = useDraggable({ id, data })
  const droppable = useDroppable({ id, data })
  const nodeRef = useComposedRef<HTMLElement>(draggable.setNodeRef, droppable.setNodeRef)
  const handleProps: AttachmentHandleProps = {
    ref: draggable.setActivatorNodeRef,
    ...draggable.attributes,
    ...draggable.listeners,
  }
  const remove = useCallback(() => {
    const path = editor.api.findPath(blockElement)
    if (path) editor.tf.removeNodes({ at: path })
  }, [editor, blockElement])
  return {
    isDragging: draggable.isDragging,
    nodeRef,
    handleProps,
    dropLine: useDropLine(id),
    remove,
  }
}

export function useAttachmentDropTarget(element: TElement) {
  const editor = useEditorRef()
  const id = useId()
  const data: AttachmentDndData = { editor, element }
  const { setNodeRef } = useDroppable({ id, data })
  return { nodeRef: setNodeRef, dropLine: useDropLine(id) }
}
