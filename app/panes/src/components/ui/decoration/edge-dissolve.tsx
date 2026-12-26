import type { CSSProperties } from 'react'
import { cn } from '@/lib/styling/class-names'

type DissolveEdge = 'top' | 'bottom'

interface DissolveLayerSpec {
  blur: number
  stops: number[]
}

const TRANSPARENT = 'transparent'
const OPAQUE = 'black'
const FULL_STOP_COUNT = 4
const FULL_COLORS = [TRANSPARENT, OPAQUE, OPAQUE, TRANSPARENT]
const HALF_COLORS = [TRANSPARENT, OPAQUE]

const LAYERS: DissolveLayerSpec[] = [
  { blur: 1, stops: [0, 0.1, 0.3, 0.4] },
  { blur: 2, stops: [0.1, 0.2, 0.4, 0.5] },
  { blur: 4, stops: [0.15, 0.3, 0.5, 0.6] },
  { blur: 8, stops: [0.2, 0.4, 0.6, 0.7] },
  { blur: 16, stops: [0.4, 0.6, 0.8, 0.9] },
  { blur: 32, stops: [0.6, 0.8] },
  { blur: 64, stops: [0.7, 1] },
]

function layerStyle(layer: DissolveLayerSpec, height: number): CSSProperties {
  const [firstStop = 0] = layer.stops
  const lastStop = layer.stops.at(-1) ?? firstStop
  const isFull = layer.stops.length === FULL_STOP_COUNT
  const top = Math.max(0, height * firstStop - layer.blur)
  const bottom = isFull ? Math.max(0, height * (1 - lastStop) - layer.blur) : 0
  const colors = isFull ? FULL_COLORS : HALF_COLORS
  const stopsCss = layer.stops
    .map((s, i) => `${colors[i]} ${(height * s - top).toFixed(2)}px`)
    .join(', ')
  const mask = `linear-gradient(to bottom, ${stopsCss})`
  const backdrop = `blur(${layer.blur}px)`

  return {
    position: 'absolute',
    left: 0,
    right: 0,
    top,
    bottom,
    backdropFilter: backdrop,
    WebkitBackdropFilter: backdrop,
    maskImage: mask,
    WebkitMaskImage: mask,
  }
}

function edgeStyle(edge: DissolveEdge, height: number): CSSProperties {
  const isTop = edge === 'top'

  return {
    height,
    top: isTop ? 0 : undefined,
    bottom: isTop ? undefined : 0,
    transform: isTop ? 'scaleY(-1)' : undefined,
    pointerEvents: 'none',
  }
}

interface EdgeDissolveProps {
  edge: DissolveEdge
  height: number
  className?: string
}

export function EdgeDissolve({ edge, height, className }: EdgeDissolveProps) {
  return (
    <div
      aria-hidden="true"
      data-testid="edge-dissolve"
      data-edge={edge}
      className={cn('absolute inset-x-0 [contain:paint]', className)}
      style={edgeStyle(edge, height)}
    >
      {LAYERS.map((layer, i) => (
        <div key={i} style={layerStyle(layer, height)} />
      ))}
    </div>
  )
}
