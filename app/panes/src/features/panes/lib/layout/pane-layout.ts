import { nanoid } from 'nanoid'
import { DEFAULT_SPLIT_RATIO, MIN_PANE_SIZE } from '../../constants/pane'
import type { LayoutLeaf } from '../../types/layout/layout-leaf'
import type { LayoutNode } from '../../types/layout/layout-node'
import type { LayoutSplit } from '../../types/layout/layout-split'
import type { SplitDirection } from '../../types/drop/split-direction'
import type { SplitPlacement } from '../../types/drop/split-placement'

const LEAF = 'pane'
const SPLIT = 'split'
const HORIZONTAL = 'horizontal'
const VERTICAL = 'vertical'
const BEFORE = 'before'
const FIRST = 'first'
const SECOND = 'second'
const MAX_MIN_PANE_SIZE = 49

interface Travel {
  axis: SplitDirection
  from: typeof FIRST | typeof SECOND
}

const ADJACENT_TRAVEL = {
  left: { axis: HORIZONTAL, from: SECOND },
  right: { axis: HORIZONTAL, from: FIRST },
  up: { axis: VERTICAL, from: SECOND },
  down: { axis: VERTICAL, from: FIRST },
} as const satisfies Record<string, Travel>

interface Insertion {
  targetId: string
  newLeaf: LayoutLeaf
  direction: SplitDirection
  placement: SplitPlacement
}

interface SplitRequest {
  direction: SplitDirection
  placement?: SplitPlacement
  leafId?: string
}

export function createLeaf(id: string): LayoutLeaf {
  return { type: LEAF, id }
}

function createSplit(
  direction: SplitDirection,
  first: LayoutNode,
  second: LayoutNode,
  sizes: [number, number] = DEFAULT_SPLIT_RATIO,
): LayoutSplit {
  return { type: SPLIT, id: nanoid(), direction, sizes: normalizeSizes(sizes), first, second }
}

function normalizeSizes(sizes: [number, number]): [number, number] {
  const a = Number.isFinite(sizes[0]) ? sizes[0] : DEFAULT_SPLIT_RATIO[0]
  const b = Number.isFinite(sizes[1]) ? sizes[1] : DEFAULT_SPLIT_RATIO[1]
  const total = a + b
  if (total <= 0) return DEFAULT_SPLIT_RATIO
  const norm: [number, number] = [(a / total) * 100, (b / total) * 100]
  const min = Math.min(MIN_PANE_SIZE, MAX_MIN_PANE_SIZE)
  if (norm[0] < min) return [min, 100 - min]
  if (norm[1] < min) return [100 - min, min]
  return norm
}

export function findLeaf(root: LayoutNode, paneId: string): LayoutLeaf | null {
  if (root.type === LEAF) return root.id === paneId ? root : null
  return findLeaf(root.first, paneId) ?? findLeaf(root.second, paneId)
}

export function findSplit(root: LayoutNode, splitId: string): LayoutSplit | null {
  if (root.type === LEAF) return null
  if (root.id === splitId) return root
  return findSplit(root.first, splitId) ?? findSplit(root.second, splitId)
}

export function getAllLeafIds(root: LayoutNode): string[] {
  if (root.type === LEAF) return [root.id]
  return [...getAllLeafIds(root.first), ...getAllLeafIds(root.second)]
}

export function getFirstLeafId(root: LayoutNode): string {
  if (root.type === LEAF) return root.id
  return getFirstLeafId(root.first)
}

export function splitLayout(
  root: LayoutNode,
  paneId: string,
  request: SplitRequest,
): { layout: LayoutNode; newPaneId: string } | null {
  const { direction, placement = 'after', leafId } = request
  const newPaneId = leafId ?? nanoid()
  const layout = insertLeaf(root, {
    targetId: paneId,
    newLeaf: createLeaf(newPaneId),
    direction,
    placement,
  })
  if (!layout) return null
  return { layout, newPaneId }
}

function wrapLeaf(node: LayoutLeaf, insertion: Insertion): LayoutNode | null {
  if (node.id !== insertion.targetId) return null
  const { newLeaf, direction, placement } = insertion
  const first = placement === BEFORE ? newLeaf : node
  const second = placement === BEFORE ? node : newLeaf
  return createSplit(direction, first, second)
}

function insertLeaf(node: LayoutNode, insertion: Insertion): LayoutNode | null {
  if (node.type === LEAF) return wrapLeaf(node, insertion)
  const newFirst = insertLeaf(node.first, insertion)
  if (newFirst) return { ...node, first: newFirst }
  const newSecond = insertLeaf(node.second, insertion)
  if (newSecond) return { ...node, second: newSecond }
  return null
}

export function closeLayout(root: LayoutNode, paneId: string): LayoutNode | null {
  if (root.type === LEAF) return root.id === paneId ? null : root
  const newFirst = closeLayout(root.first, paneId)
  const newSecond = closeLayout(root.second, paneId)
  if (newFirst === null && newSecond === null) return null
  if (newFirst === null) return newSecond
  if (newSecond === null) return newFirst
  return { ...root, first: newFirst, second: newSecond }
}

export function updateSplitSizes(
  root: LayoutNode,
  splitId: string,
  sizes: [number, number],
): LayoutNode {
  if (root.type === LEAF) return root
  if (root.id === splitId) return { ...root, sizes: normalizeSizes(sizes) }
  return {
    ...root,
    first: updateSplitSizes(root.first, splitId, sizes),
    second: updateSplitSizes(root.second, splitId, sizes),
  }
}

export function distributeSplit(root: LayoutNode, splitId: string): LayoutNode {
  return updateSplitSizes(root, splitId, DEFAULT_SPLIT_RATIO)
}

export function normalizeLayout(root: LayoutNode): LayoutNode {
  if (root.type === LEAF) return root
  const first = normalizeLayout(root.first)
  const second = normalizeLayout(root.second)
  return { ...root, sizes: normalizeSizes(root.sizes), first, second }
}

export function getAdjacentLeafId(
  root: LayoutNode,
  paneId: string,
  direction: keyof typeof ADJACENT_TRAVEL,
): string | null {
  return findAdjacent(root, paneId, ADJACENT_TRAVEL[direction])
}

function crossedChild(split: LayoutSplit, paneId: string, travel: Travel): LayoutNode | null {
  if (split.direction !== travel.axis) return null
  const origin = travel.from === FIRST ? split.first : split.second
  if (!getAllLeafIds(origin).includes(paneId)) return null
  return travel.from === FIRST ? split.second : split.first
}

function findAdjacent(root: LayoutNode, paneId: string, travel: Travel): string | null {
  if (root.type === LEAF) return null
  const destination = crossedChild(root, paneId, travel)
  if (destination) return getFirstLeafId(destination)
  return findAdjacent(root.first, paneId, travel) ?? findAdjacent(root.second, paneId, travel)
}
