import { useCallback, useState } from 'react'
import { cn } from '@/lib/styling/class-names'
import { getPaneDropZoneFromRect } from '../../lib/layout/pane-drop-zones'
import type { PaneDropZone } from '../../types/drop/pane-drop-zone'

interface SplitDropOverlayProps {
  activeZoneOverride?: PaneDropZone
  onDrop: (zone: PaneDropZone, e: React.DragEvent) => void
  visible: boolean
}

const zoneStyles: Record<string, string> = {
  left: 'right-1/2 inset-y-1 left-1 rounded-lg',
  right: 'left-1/2 inset-y-1 right-1 rounded-lg',
  top: 'bottom-1/2 inset-x-1 top-1 rounded-lg',
  bottom: 'top-1/2 inset-x-1 bottom-1 rounded-lg',
  center: 'inset-1 rounded-lg',
}

function zoneAt(e: React.DragEvent): PaneDropZone {
  const rect = e.currentTarget.getBoundingClientRect()
  return getPaneDropZoneFromRect({ x: e.clientX, y: e.clientY }, rect)
}

function leftOverlay(e: React.DragEvent): boolean {
  const relatedTarget = e.relatedTarget as HTMLElement | null
  const currentTarget = e.currentTarget as HTMLElement
  return !relatedTarget || !currentTarget.contains(relatedTarget)
}

function useOverlayHandlers(onDrop: SplitDropOverlayProps['onDrop']) {
  const [activeZone, setActiveZone] = useState<PaneDropZone>(null)

  const handleDragOver = useCallback((e: React.DragEvent) => {
    e.preventDefault()
    e.stopPropagation()
    e.dataTransfer.dropEffect = 'move'
    setActiveZone(zoneAt(e))
  }, [])

  const handleDrop = useCallback(
    (e: React.DragEvent) => {
      e.preventDefault()
      e.stopPropagation()
      const zone = zoneAt(e)
      setActiveZone(null)
      onDrop(zone, e)
    },
    [onDrop],
  )

  const handleDragLeave = useCallback((e: React.DragEvent) => {
    if (leftOverlay(e)) setActiveZone(null)
  }, [])

  return { activeZone, handleDragOver, handleDrop, handleDragLeave }
}

function ZoneHighlight({ zone }: { zone: keyof typeof zoneStyles }) {
  return (
    <div
      className={cn(
        'pointer-events-none absolute border-2 border-secondary bg-secondary/14 shadow-[0_0_0_1px_color-mix(in_oklch,var(--color-secondary)_25%,transparent)] transition-all duration-100',
        zoneStyles[zone],
      )}
    />
  )
}

export function SplitDropOverlay({ activeZoneOverride, onDrop, visible }: SplitDropOverlayProps) {
  const { activeZone, handleDragOver, handleDrop, handleDragLeave } = useOverlayHandlers(onDrop)
  const effectiveZone = activeZoneOverride ?? activeZone

  if (!visible) return null

  return (
    <div
      data-split-drop-overlay
      className={cn(
        'absolute inset-0 z-50',
        activeZoneOverride !== undefined && 'pointer-events-none',
      )}
      onDragOver={handleDragOver}
      onDrop={handleDrop}
      onDragLeave={handleDragLeave}
    >
      {effectiveZone && <ZoneHighlight zone={effectiveZone} />}
    </div>
  )
}
