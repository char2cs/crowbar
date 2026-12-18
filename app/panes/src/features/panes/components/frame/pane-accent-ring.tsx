import { useMemo, type CSSProperties } from 'react'
import type { PanePosition } from '../../types/pane/pane-position'
import { buildPaneAccentStyle } from '../../lib/layout/pane-border'

type Sidebar = { side: 'left' | 'right'; open: boolean }

interface PaneAccentRingProps {
  position: PanePosition
  sidebarPosition: 'left' | 'right'
  sidebarOpen: boolean
  visible: boolean
}

function ringStyleOf(position: PanePosition, sidebar: Sidebar): CSSProperties {
  const accent = buildPaneAccentStyle(position, sidebar)
  return {
    position: 'absolute',
    left: accent.marginLeft,
    top: accent.marginTop,
    right: accent.marginRight,
    bottom: accent.marginBottom,
    borderTop: accent.borderTop,
    borderLeft: accent.borderLeft,
    borderRight: accent.borderRight,
    borderBottom: accent.borderBottom,
    borderTopLeftRadius: accent.borderTopLeftRadius,
    borderTopRightRadius: accent.borderTopRightRadius,
    borderBottomLeftRadius: accent.borderBottomLeftRadius,
    borderBottomRightRadius: accent.borderBottomRightRadius,
  }
}

export function PaneAccentRing({
  position,
  sidebarPosition,
  sidebarOpen,
  visible,
}: PaneAccentRingProps) {
  const ringStyle = useMemo<CSSProperties>(
    () => ringStyleOf(position, { side: sidebarPosition, open: sidebarOpen }),
    [position, sidebarPosition, sidebarOpen],
  )

  return (
    <div
      data-pane-accent=""
      aria-hidden="true"
      className="pointer-events-none absolute z-[2] transition-opacity duration-150"
      style={{ ...ringStyle, opacity: visible ? 1 : 0 }}
    />
  )
}
