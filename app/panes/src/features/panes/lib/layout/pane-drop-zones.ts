import type { PaneDropZone } from '../../types/drop/pane-drop-zone'
import type { SplitDirection } from '../../types/drop/split-direction'
import type { SplitPlacement } from '../../types/drop/split-placement'

const LEFT = 'left'
const RIGHT = 'right'
const TOP = 'top'
const BOTTOM = 'bottom'
const CENTER = 'center'
const EDGE_THRESHOLD = 0.25

export function getPaneDropZoneFromRect(
  point: { x: number; y: number },
  rect: Pick<DOMRect, 'left' | 'top' | 'width' | 'height'>,
): PaneDropZone {
  const nx = (point.x - rect.left) / rect.width
  const ny = (point.y - rect.top) / rect.height
  const closestToLeft = nx < ny && nx < 1 - ny
  const closestToRight = 1 - nx < ny && 1 - nx < 1 - ny

  if (nx < EDGE_THRESHOLD && closestToLeft) return LEFT
  if (nx > 1 - EDGE_THRESHOLD && closestToRight) return RIGHT
  if (ny < EDGE_THRESHOLD) return TOP
  if (ny > 1 - EDGE_THRESHOLD) return BOTTOM
  return CENTER
}

export function getPaneSplitDropOptions(
  zone: PaneDropZone,
): { direction: SplitDirection; placement: SplitPlacement } | null {
  if (!zone || zone === CENTER) return null

  const horizontal = zone === LEFT || zone === RIGHT
  const leading = zone === LEFT || zone === TOP
  return {
    direction: horizontal ? 'horizontal' : 'vertical',
    placement: leading ? 'before' : 'after',
  }
}
