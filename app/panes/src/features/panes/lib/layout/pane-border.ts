import type { CSSProperties } from 'react'
import type { PanePosition } from '../../types/pane/pane-position'
import { CHROME_ROW_HEIGHT_PX } from '@/lib/bridge/chrome-metrics'

const LEFT = 'left'
const RIGHT = 'right'
const TOP = 'top'
const BOTTOM = 'bottom'
const NONE = 'none'
const ZERO = '0'
const GUTTER = '1px'
const RADIUS = 'var(--radius-lg)'
const REST_BORDER = '1px solid var(--pane-border)'
const ACCENT_BORDER = 'var(--pane-accent-width) solid var(--pane-accent)'
const INNER_BORDER = '1px solid var(--border)'
const HEADER_ICON_HEIGHT_PX = 28

type Edge = typeof LEFT | typeof TOP | typeof RIGHT | typeof BOTTOM

interface Sidebar {
  side: typeof LEFT | typeof RIGHT
  open: boolean
}

function isWindowEdge(edge: Edge, position: PanePosition, sidebar: Sidebar): boolean {
  const shielded = (side: Sidebar['side']) => sidebar.open && sidebar.side === side
  switch (edge) {
    case TOP:
      return false
    case LEFT:
      return position.atLeft && !shielded(LEFT)
    case RIGHT:
      return position.atRight && !shielded(RIGHT)
    case BOTTOM:
      return position.atBottom
  }
}

function buildPaneStyle(position: PanePosition, sidebar: Sidebar, border: string): CSSProperties {
  const we = (edge: Edge) => isWindowEdge(edge, position, sidebar)
  const headerGutter = (CHROME_ROW_HEIGHT_PX - HEADER_ICON_HEIGHT_PX) / 2
  const topGutter = position.atTop ? `${headerGutter}px` : GUTTER

  return {
    borderTop: border,
    borderLeft: we(LEFT) ? NONE : border,
    borderRight: we(RIGHT) ? NONE : border,
    borderBottom: we(BOTTOM) ? NONE : border,
    borderTopLeftRadius: we(LEFT) ? ZERO : RADIUS,
    borderTopRightRadius: we(RIGHT) ? ZERO : RADIUS,
    borderBottomLeftRadius: we(LEFT) || we(BOTTOM) ? ZERO : RADIUS,
    borderBottomRightRadius: we(RIGHT) || we(BOTTOM) ? ZERO : RADIUS,
    marginLeft: position.atLeft ? ZERO : GUTTER,
    marginTop: we(TOP) ? ZERO : topGutter,
    marginRight: position.atRight ? ZERO : GUTTER,
    marginBottom: we(BOTTOM) ? ZERO : GUTTER,
  }
}

export function buildPaneContentStyle(position: PanePosition, sidebar: Sidebar): CSSProperties {
  return buildPaneStyle(position, sidebar, REST_BORDER)
}

export function buildPaneAccentStyle(position: PanePosition, sidebar: Sidebar): CSSProperties {
  return buildPaneStyle(position, sidebar, ACCENT_BORDER)
}

export function buildInnerViewStyle(facingChatEdge: Exclude<Edge, typeof BOTTOM>): CSSProperties {
  const facing = (edge: Edge) => (facingChatEdge === edge ? INNER_BORDER : NONE)

  return {
    borderTop: facing(TOP),
    borderLeft: facing(LEFT),
    borderRight: facing(RIGHT),
    borderBottom: NONE,
    borderTopLeftRadius: ZERO,
    borderTopRightRadius: ZERO,
    borderBottomLeftRadius: ZERO,
    borderBottomRightRadius: ZERO,
  }
}
