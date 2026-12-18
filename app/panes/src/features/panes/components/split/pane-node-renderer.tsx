import { memo, useCallback, useRef, type RefObject } from 'react'
import { usePaneActions, usePaneById } from '@/features/workspace/stores/hooks/use-pane-store'
import type { LayoutLeaf } from '../../types/layout/layout-leaf'
import type { LayoutNode } from '../../types/layout/layout-node'
import type { LayoutSplit } from '../../types/layout/layout-split'
import type { PanePosition } from '../../types/pane/pane-position'
import type { SplitDirection } from '../../types/drop/split-direction'
import { ROOT_PANE_POSITION } from '../../types/pane/pane-position'
import { PaneContainer } from '../frame/pane-container'
import { PaneBoundary } from '../frame/pane-boundary'
import { PaneSash } from './pane-sash'

const HORIZONTAL = 'horizontal'
const FLEX_CHILD_CLASS = 'min-h-0 min-w-0 grow-0 shrink'

interface PaneNodeRendererProps {
  node: LayoutNode
  hiddenPaneId?: string | null
  position?: PanePosition
  showing?: boolean
}

function firstChildPosition(parent: PanePosition, direction: SplitDirection): PanePosition {
  if (direction === HORIZONTAL) return { ...parent, atRight: false }
  return { ...parent, atBottom: false }
}

function secondChildPosition(parent: PanePosition, direction: SplitDirection): PanePosition {
  if (direction === HORIZONTAL) return { ...parent, atLeft: false }
  return { ...parent, atTop: false }
}

function LeafNode({
  node,
  hiddenPaneId,
  position,
  showing,
}: Required<Omit<PaneNodeRendererProps, 'node'>> & { node: LayoutLeaf }) {
  const pane = usePaneById(node.id)
  if (hiddenPaneId === node.id) {
    return <div className="h-full w-full bg-transparent" aria-hidden="true" />
  }
  if (!pane) return null
  return (
    <PaneBoundary paneId={node.id}>
      <PaneContainer pane={pane} position={position} showing={showing} />
    </PaneBoundary>
  )
}

function SplitChild({
  node,
  basis,
  childRef,
  shared,
}: {
  node: LayoutNode
  basis: number
  childRef: RefObject<HTMLDivElement | null>
  shared: Required<Pick<PaneNodeRendererProps, 'hiddenPaneId' | 'position' | 'showing'>>
}) {
  return (
    <div ref={childRef} className={FLEX_CHILD_CLASS} style={{ flexBasis: `${basis}%` }}>
      <PaneNodeRenderer node={node} {...shared} />
    </div>
  )
}

function useSplitResize(splitId: string) {
  const { resizePaneSplit } = usePaneActions()
  const containerRef = useRef<HTMLDivElement>(null)
  const firstPaneRef = useRef<HTMLDivElement>(null)
  const secondPaneRef = useRef<HTMLDivElement>(null)
  const handleResizeCommit = useCallback(
    (sizes: [number, number]) => resizePaneSplit(splitId, sizes),
    [splitId, resizePaneSplit],
  )
  return { containerRef, firstPaneRef, secondPaneRef, handleResizeCommit }
}

function SplitNode({
  node,
  hiddenPaneId,
  position,
  showing,
}: Required<Omit<PaneNodeRendererProps, 'node'>> & { node: LayoutSplit }) {
  const { containerRef, firstPaneRef, secondPaneRef, handleResizeCommit } = useSplitResize(node.id)
  const shared = (child: PanePosition) => ({ hiddenPaneId, showing, position: child })

  return (
    <div
      ref={containerRef}
      className={`flex h-full w-full ${node.direction === HORIZONTAL ? 'flex-row' : 'flex-col'}`}
    >
      <SplitChild
        node={node.first}
        basis={node.sizes[0]}
        childRef={firstPaneRef}
        shared={shared(firstChildPosition(position, node.direction))}
      />
      <PaneSash
        direction={node.direction}
        sizes={node.sizes}
        containerRef={containerRef}
        firstPaneRef={firstPaneRef}
        secondPaneRef={secondPaneRef}
        onResizeCommit={handleResizeCommit}
      />
      <SplitChild
        node={node.second}
        basis={node.sizes[1]}
        childRef={secondPaneRef}
        shared={shared(secondChildPosition(position, node.direction))}
      />
    </div>
  )
}

export const PaneNodeRenderer = memo(function PaneNodeRenderer({
  node,
  hiddenPaneId = null,
  position = ROOT_PANE_POSITION,
  showing = true,
}: PaneNodeRendererProps) {
  const shared = { hiddenPaneId, position, showing }
  if (node.type === 'pane') return <LeafNode node={node} {...shared} />
  return <SplitNode node={node} {...shared} />
})
