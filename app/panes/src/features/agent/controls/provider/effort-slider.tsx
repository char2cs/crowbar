import { useCallback, useEffect, useRef } from 'react'
<<<<<<< HEAD:app/panes/src/features/agent/controls/effort-slider.tsx
import { cn } from '@/lib/styling/class-names'
import { effortLabel } from '@/features/agent/controls/model/agent-selection-efforts'
=======
import { cn } from '@/lib/styling/class-names'
import { effortLabel } from '@/features/agent/controls/model/agent-selection-efforts'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/agent/controls/provider/effort-slider.tsx

const PERCENT = 100
const EFFORT_UP_KEYS = ['ArrowRight', 'ArrowUp']
const EFFORT_DOWN_KEYS = ['ArrowLeft', 'ArrowDown']

function levelIndexAt(track: HTMLDivElement, clientX: number, count: number): number {
  const rect = track.getBoundingClientRect()
  const ratio = rect.width === 0 ? 0 : Math.max(0, Math.min(1, (clientX - rect.left) / rect.width))
  return Math.round(ratio * (count - 1))
}

function followPointer(
  track: HTMLDivElement,
  pick: (track: HTMLDivElement, clientX: number) => void,
  onStop: () => void,
): () => void {
  const onMove = (moveEvent: PointerEvent) => pick(track, moveEvent.clientX)
  const stop = () => {
    window.removeEventListener('pointermove', onMove)
    window.removeEventListener('pointerup', stop)
    window.removeEventListener('pointercancel', stop)
    onStop()
  }
  window.addEventListener('pointermove', onMove)
  window.addEventListener('pointerup', stop)
  window.addEventListener('pointercancel', stop)
  return stop
}

function useEffortDrag(levels: string[], onPick: (level: string) => void) {
  const draggingRef = useRef<(() => void) | null>(null)
  const clearDrag = useCallback(() => {
    draggingRef.current = null
  }, [])
  const pickAt = useCallback(
    (track: HTMLDivElement, clientX: number) => {
      const nextLevel = levels[levelIndexAt(track, clientX, levels.length)]
      if (nextLevel) onPick(nextLevel)
    },
    [levels, onPick],
  )
  const onPointerDown = useCallback(
    (event: React.PointerEvent<HTMLDivElement>) => {
      if (levels.length === 0) return
      event.preventDefault()
      pickAt(event.currentTarget, event.clientX)
      draggingRef.current?.()
      draggingRef.current = followPointer(event.currentTarget, pickAt, clearDrag)
    },
    [levels, pickAt, clearDrag],
  )
  useEffect(() => () => draggingRef.current?.(), [])
  return onPointerDown
}

function effortStep(key: string): number {
  if (EFFORT_UP_KEYS.includes(key)) return 1
  if (EFFORT_DOWN_KEYS.includes(key)) return -1
  return 0
}

function effortKeyHandler(levels: string[], index: number, onPick: (level: string) => void) {
  return (event: React.KeyboardEvent<HTMLDivElement>) => {
    const step = effortStep(event.key)
    if (step === 0) return
    event.preventDefault()
    const next = levels[Math.max(0, Math.min(index + step, levels.length - 1))]
    if (next) onPick(next)
  }
}

function EffortThumb({ pct }: { pct: number }) {
  return (
    <>
      <div
        data-slot="effort-thumb"
        className="pointer-events-none absolute inset-y-0 left-0 rounded-full bg-primary transition-[width]"
        style={{ width: `${pct}%` }}
      />
      <div
        className="-translate-y-1/2 -translate-x-1/2 pointer-events-none absolute top-1/2 size-4 rounded-full border-2 border-primary bg-popover shadow-[0_1px_3px_oklch(0_0_0/28%)] transition-[left]"
        style={{ left: `${pct}%` }}
      />
    </>
  )
}

function EffortLevelButton({
  level,
  current,
  onPick,
}: {
  level: string
  current: boolean
  onPick: (level: string) => void
}) {
  return (
    <button
      type="button"
      onClick={() => onPick(level)}
      className={cn(
        'rounded px-1 py-0.5 text-[10px] hover:bg-muted hover:text-foreground',
        current ? 'font-bold text-foreground' : 'text-muted-foreground',
      )}
    >
      {effortLabel(level)}
    </button>
  )
}

function EffortTrack({
  levels,
  shown,
  shownLabel,
  onPick,
}: {
  levels: string[]
  shown: string
  shownLabel: string
  onPick: (level: string) => void
}) {
  const knownIndex = levels.indexOf(shown)
  const index = Math.max(0, knownIndex)
  const pct = levels.length > 1 ? Math.round((index / (levels.length - 1)) * PERCENT) : 0
  const onPointerDown = useEffortDrag(levels, onPick)
  return (
    <div className="px-1.5 py-2">
      <div
        role="slider"
        aria-label="Reasoning effort"
        aria-valuemin={0}
        aria-valuemax={levels.length - 1}
        aria-valuenow={knownIndex === -1 ? undefined : index}
        aria-valuetext={shown ? shownLabel : ''}
        tabIndex={0}
        onPointerDown={onPointerDown}
        onKeyDown={effortKeyHandler(levels, index, onPick)}
        className="relative h-1 cursor-grab touch-none rounded-full bg-muted active:cursor-grabbing"
      >
        {knownIndex !== -1 && <EffortThumb pct={pct} />}
      </div>
    </div>
  )
}

export function EffortSlider({
  levels,
  effort,
  defaultEffort,
  onPick,
}: {
  levels: string[]
  effort: string
  defaultEffort: string
  onPick: (level: string) => void
}) {
  const shown = effort || defaultEffort
  const shownLabel = effort ? effortLabel(effort) : `${effortLabel(defaultEffort)} (default)`
  if (levels.length === 0) return null

  return (
    <div className="border-border/60 border-t px-2.5 pt-2.5 pb-2">
      <div className="mb-2.5 flex items-baseline justify-between text-muted-foreground text-xs">
        <span>Effort</span>
        <b className="font-semibold text-foreground">{shown ? shownLabel : ''}</b>
      </div>
      <EffortTrack levels={levels} shown={shown} shownLabel={shownLabel} onPick={onPick} />
      <div className="mt-2.5 flex justify-between">
        {levels.map((level) => (
          <EffortLevelButton key={level} level={level} current={level === shown} onPick={onPick} />
        ))}
      </div>
    </div>
  )
}
