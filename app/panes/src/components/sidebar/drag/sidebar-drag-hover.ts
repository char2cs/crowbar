import { dropLineBox, dropLineBoxX } from '@/components/layout/drop-indicator/drop-indicator'
import { anyModeAllowed, NO_MODES } from '@/components/tree-dnd/policy/drop-core'
import type { DropPolicy } from '@/components/tree-dnd/policy/drop-policy'
import { createDropHitTest, createDropRowDom } from '@/components/tree-dnd/hit/drop-dom'
import type { DropZone } from '@/components/tree-dnd/policy/drop-zone'
import type { DropRowSpec } from '@/components/tree-dnd/hit/drop-row-spec'
import { getPaneDropZoneFromRect } from '@/features/panes/lib/layout/pane-drop-zones'
import type { PaneDropZone } from '@/features/panes/types/drop/pane-drop-zone'
import { setDropHover } from '@/features/panes/stores/drag-store'
import { SIDEBAR_DROP_POLICY } from '@/components/sidebar/drop/sidebar-drop-policy'
import type { DragRow } from '../row/drag/drag-row'
import type { SidebarPaneHit } from '../pane-hit/sidebar-pane-hit'
import type { ResolvedPaneHit } from '../pane-hit/resolved-pane-hit'

const SIDEBAR_DRAG_ROW_SPEC: DropRowSpec = {
  kinds: {
    branch: 'data-sidebar-branch-drop',
    folder: 'data-sidebar-folder-drop',
    chat: 'data-sidebar-chat-drop',
    workflow: 'data-sidebar-workflow-drop',
  },
  parentAttr: 'data-sidebar-drop-parent',
  strings: { path: 'data-sidebar-path' },
  flags: {
    expanded: 'data-sidebar-expanded',
    hasChildren: 'data-sidebar-children',
    inRecents: 'data-sidebar-recents-row',
  },
}

export const rowDom = createDropRowDom<DragRow>(SIDEBAR_DRAG_ROW_SPEC)

export function cycleSafeAllowedModes(subjects: readonly DragRow[], target: DragRow) {
  const allowed = SIDEBAR_DROP_POLICY.allowedModes(subjects, target)
  if (!anyModeAllowed(allowed)) return allowed
  const path = target.path ?? ''
  return subjects.some((s) => path.includes(`/${s.id}/`)) ? NO_MODES : allowed
}

const SIDEBAR_DRAG_POLICY: DropPolicy<DragRow, DragRow> = {
  allowedModes: cycleSafeAllowedModes,
  edgeBandFor: SIDEBAR_DROP_POLICY.edgeBandFor,
}

export const PANE_DROP_ATTR = 'data-pane-drop'

const PANE_HIT_ATTR = 'data-pane-hit'

const paneZone: DropZone<DragRow, ResolvedPaneHit> = {
  attr: PANE_DROP_ATTR,
  hit: (_subjects, el, point) => {
    const paneId = el.getAttribute(PANE_DROP_ATTR)
    if (!paneId) return null
    const rect = el.getBoundingClientRect()
    if (rect.width <= 0 || rect.height <= 0) return null
    const zone: PaneDropZone = getPaneDropZoneFromRect(point, rect)
    return { kind: 'pane', paneId, zone: zone ?? 'center', el }
  },
}

export const hitTest = createDropHitTest<DragRow, DragRow, ResolvedPaneHit>(
  rowDom,
  SIDEBAR_DRAG_POLICY,
  [paneZone],
)

type Hit = ReturnType<typeof hitTest>

function setDropLineBox(el: HTMLDivElement, box: ReturnType<typeof dropLineBox>) {
  const left = `${box.left}px`
  const top = `${box.top}px`
  const width = `${box.width}px`
  if (el.style.left !== left) el.style.left = left
  if (el.style.top !== top) el.style.top = top
  if (el.style.width !== width) el.style.width = width
}

export function paintDropLine(el: HTMLDivElement | null, hit: Hit): void {
  if (!el) return
  if (hit?.kind !== 'row' || hit.row.mode === 'into') {
    el.style.display = 'none'
    return
  }
  const box =
    hit.axis === 'x' ? dropLineBoxX(hit.rect, hit.row.mode) : dropLineBox(hit.rect, hit.row.mode)
  el.style.display = 'block'
  if (el.dataset.dropIndicator !== hit.row.mode) el.dataset.dropIndicator = hit.row.mode
  const height = 'height' in box ? `${box.height}px` : ''
  if (el.style.height !== height) el.style.height = height
  setDropLineBox(el, box)
}

export function followDropLine(el: HTMLDivElement | null): void {
  if (el) el.style.transition = 'none'
}

export function settleDropLine(el: HTMLDivElement | null): void {
  if (el) el.style.transition = ''
}

export function samePaneHit(a: SidebarPaneHit | null, b: SidebarPaneHit | null): boolean {
  if (a === null || b === null) return a === b
  return a.paneId === b.paneId && a.zone === b.zone
}

export function paintPaneHit(prev: ResolvedPaneHit | null, next: ResolvedPaneHit | null): void {
  if ((prev?.el ?? null) === (next?.el ?? null)) return
  prev?.el.removeAttribute(PANE_HIT_ATTR)
  next?.el.setAttribute(PANE_HIT_ATTR, '')
}

export function publishPaneZonePreview(hit: SidebarPaneHit | null): void {
  setDropHover({ paneId: hit?.paneId ?? null, zone: hit?.zone ?? null })
}
