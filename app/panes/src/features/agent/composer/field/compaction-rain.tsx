import { useMemo, type CSSProperties } from 'react'

const CELL = 6
const ROWS = 14
const PATTERN_HEIGHT = CELL * ROWS
const LAYER_HEIGHT = 640
const HEAD_OPACITY = 0.34
const FADE_BASE = 0.07
const FADE_RANGE = 0.17
const STREAK_MIN = 3
const STREAK_MAX = 5
const DOT_RADIUS = 1.4
const SEED_STEP = 0x6d2b79f5
const FOLD_A = 15
const FOLD_B = 7
const FOLD_C = 14
const MIX_B = 61
const UINT32_RANGE = 4294967296
const LAYER_SPECS = [
  { numerator: 2, denominator: 5, seconds: 2.8 },
  { numerator: 1, denominator: 3, seconds: 4.2 },
]

interface Dot {
  cx: number
  cy: number
  opacity: number
}

interface Layer {
  id: string
  seconds: number
  dots: Dot[]
}

interface Streak {
  column: number
  top: number
  length: number
}

type IntSource = (lo: number, hi: number) => number

function seeded(seed: number): () => number {
  let a = seed
  return () => {
    a = (a + SEED_STEP) | 0
    let t = Math.imul(a ^ (a >>> FOLD_A), 1 | a)
    t = (t + Math.imul(t ^ (t >>> FOLD_B), MIX_B | t)) ^ t
    return ((t ^ (t >>> FOLD_C)) >>> 0) / UINT32_RANGE
  }
}

function streakDots({ column, top, length }: Streak): Dot[] {
  return Array.from({ length }, (_, s) => ({
    cx: column * CELL + CELL / 2,
    cy: ((top + s) % ROWS) * CELL + CELL / 2,
    opacity:
      s === length - 1 ? HEAD_OPACITY : Number((FADE_BASE + (FADE_RANGE * s) / length).toFixed(2)),
  }))
}

function layerDots(count: number, cols: number, int: IntSource): Dot[] {
  const free = Array.from({ length: cols }, (_, c) => c)
  const streaks = Array.from({ length: count }, () => ({
    column: free.splice(int(0, free.length - 1), 1)[0],
    top: int(0, ROWS - 1),
    length: int(STREAK_MIN, STREAK_MAX),
  }))
  return streaks.flatMap(streakDots)
}

function layoutFor(width: number): Layer[] {
  const rnd = seeded(width)
  const int: IntSource = (lo, hi) => lo + Math.floor(rnd() * (hi - lo + 1))
  const cols = Math.floor(width / CELL)
  return LAYER_SPECS.map(({ numerator, denominator, seconds }, k) => ({
    id: `rain-${width}-${k}`,
    seconds,
    dots: layerDots(Math.floor((cols * numerator) / denominator), cols, int),
  }))
}

function RainPattern({ layer, width }: { layer: Layer; width: number }) {
  return (
    <pattern id={layer.id} width={width} height={PATTERN_HEIGHT} patternUnits="userSpaceOnUse">
      {layer.dots.map((dot) => (
        <circle
          key={`${dot.cx}-${dot.cy}`}
          cx={dot.cx}
          cy={dot.cy}
          r={DOT_RADIUS}
          opacity={dot.opacity}
        />
      ))}
    </pattern>
  )
}

function FallingLayer({ layer, width }: { layer: Layer; width: number }) {
  return (
    <g className="fall" style={{ '--t': `${layer.seconds}s` } as CSSProperties}>
      <rect y={-PATTERN_HEIGHT} width={width} height={LAYER_HEIGHT} fill={`url(#${layer.id})`} />
    </g>
  )
}

export function CompactionRain({ width }: { width: number }) {
  const layers = useMemo(() => layoutFor(width), [width])
  return (
    <svg className="rain" width="100%" height="100%" aria-hidden="true">
      <defs>
        {layers.map((layer) => (
          <RainPattern key={layer.id} layer={layer} width={width} />
        ))}
      </defs>
      {layers.map((layer) => (
        <FallingLayer key={layer.id} layer={layer} width={width} />
      ))}
    </svg>
  )
}
