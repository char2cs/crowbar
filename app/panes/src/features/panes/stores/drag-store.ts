import { create } from 'zustand'
import { BOTTOM_PANE_ID } from '@/features/panes/constants/pane'
import { getPaneDropZoneFromRect } from '@/features/panes/lib/layout/pane-drop-zones'
import type { PaneDropZone } from '@/features/panes/types/drop/pane-drop-zone'

interface DropTarget {
  paneId: string | null
  zone: PaneDropZone
}

interface FileDrag {
  path: string
  name: string
  isDir: boolean
}

type Point = { x: number; y: number }

const CENTER = 'center'

interface DragState {
  file: FileDrag | null
  hover: DropTarget
}

const NO_TARGET: DropTarget = { paneId: null, zone: null }

export const useDragStore = create<DragState>()(() => ({ file: null, hover: NO_TARGET }))

export function startFileDrag(file: FileDrag): void {
  useDragStore.setState({ file })
}

export function endFileDrag(): void {
  if (useDragStore.getState().file !== null) useDragStore.setState({ file: null })
}

export function clearDropHover(): void {
  setDropHover(NO_TARGET)
}

export function setDropHover(next: DropTarget): void {
  const prev = useDragStore.getState().hover
  if (prev.paneId === next.paneId && prev.zone === next.zone) return
  useDragStore.setState({ hover: next.paneId === null ? NO_TARGET : next })
}

export function setDropHoverAt(point: Point): void {
  setDropHover(resolveDropTarget(point))
}

function tabBarTarget(elements: Element[]): DropTarget | null {
  const tabBar = elements
    .map((element) => element.closest<HTMLElement>('[data-tab-bar-pane-id]'))
    .find((element) => Boolean(element?.dataset.tabBarPaneId))
  const paneId = tabBar?.dataset.tabBarPaneId
  return paneId ? { paneId, zone: CENTER } : null
}

function paneContainerTarget(elements: Element[], point: Point): DropTarget | null {
  const paneContainer = elements
    .map((element) => element.closest<HTMLElement>('[data-pane-id]'))
    .find((element) => Boolean(element?.dataset.paneId))
  const paneId = paneContainer?.dataset.paneId
  if (!paneContainer || !paneId) return null
  return { paneId, zone: getPaneDropZoneFromRect(point, paneContainer.getBoundingClientRect()) }
}

function bottomPaneTarget(elements: Element[]): DropTarget | null {
  const target = elements.find((element) =>
    Boolean(element.closest<HTMLElement>('[data-bottom-pane-drop-target]')),
  )
  return target ? { paneId: BOTTOM_PANE_ID, zone: CENTER } : null
}

export function resolveDropTarget(point: Point): DropTarget {
  const elements = document.elementsFromPoint(point.x, point.y)
  if (elements.length === 0) return NO_TARGET
  return (
    tabBarTarget(elements) ??
    paneContainerTarget(elements, point) ??
    bottomPaneTarget(elements) ??
    NO_TARGET
  )
}
