import { useEffect, useLayoutEffect, useRef, useState } from 'react'
import type React from 'react'
import { buildFlickerStrip } from '@/components/ui/spinner/flicker-strip'
import { cn } from '@/lib/styling/class-names'

const SPINNERS = Object.values(
  import.meta.glob('./spinners/*.svg', { eager: true, query: '?raw', import: 'default' }),
) as string[]

const KEYFRAMES =
  '@keyframes flicker-strip{from{transform:translateX(0)}to{transform:translateX(-100%)}}'

const INK = { color: 'var(--foreground)' }

class StripCache {
  private readonly strips = new Map<number, ReturnType<typeof buildFlickerStrip>>()

  stripFor(index: number) {
    if (!this.strips.has(index)) this.strips.set(index, buildFlickerStrip(SPINNERS[index] ?? ''))
    return this.strips.get(index) ?? null
  }
}

const stripCache = new StripCache()

function useInnerMarkup(ref: React.RefObject<HTMLSpanElement | null>, markup: string) {
  useLayoutEffect(() => {
    const svg = new DOMParser().parseFromString(markup, 'image/svg+xml').documentElement
    ref.current?.replaceChildren(document.importNode(svg, true))
  }, [ref, markup])
}

function setPlayState(
  el: HTMLElement | null,
  visible: IntersectionObserverEntry['isIntersecting'],
) {
  if (!el) return
  el.style.animationPlayState = visible ? 'running' : 'paused'
  el.toggleAttribute('data-running', visible)
}

function usePauseOffscreen(
  boxRef: React.RefObject<HTMLSpanElement | null>,
  stripRef: React.RefObject<HTMLSpanElement | null>,
) {
  useEffect(() => {
    const box = boxRef.current
    if (!box || typeof IntersectionObserver === 'undefined') return

    const observer = new IntersectionObserver((entries) =>
      entries.forEach((entry) => setPlayState(stripRef.current, entry.isIntersecting)),
    )
    observer.observe(box)

    return () => observer.disconnect()
  }, [boxRef, stripRef])
}

type SpinnerStripProps = {
  strip: NonNullable<ReturnType<typeof buildFlickerStrip>>
  stripRef: React.RefObject<HTMLSpanElement | null>
}

function AnimatedStrip({ strip, stripRef }: SpinnerStripProps) {
  useInnerMarkup(stripRef, strip.markup)
  const style = {
    width: `${strip.frames * 100}%`,
    animation: `flicker-strip ${strip.duration} steps(${strip.frames}) infinite`,
  }

  return (
    <span
      ref={stripRef}
      aria-hidden="true"
      data-running=""
      className="absolute inset-y-0 left-0 data-running:will-change-transform [&>svg]:block [&>svg]:size-full! [&>svg]:mx-0!"
      style={style}
    />
  )
}

function StaticSpinner({ markup }: { markup: string }) {
  const markupRef = useRef<HTMLSpanElement>(null)

  useInnerMarkup(markupRef, markup)

  return (
    <span
      ref={markupRef}
      aria-hidden="true"
      className="size-full [&>svg]:size-full! [&>svg]:mx-0!"
    />
  )
}

export function FlickerSpinner({
  className,
  ...props
}: Omit<React.ComponentProps<'span'>, 'style'>): React.ReactElement {
  const [index] = useState(() => Math.floor(Math.random() * SPINNERS.length))
  const strip = stripCache.stripFor(index)
  const boxRef = useRef<HTMLSpanElement>(null)
  const stripRef = useRef<HTMLSpanElement>(null)

  usePauseOffscreen(boxRef, stripRef)

  return (
    <span
      ref={boxRef}
      role="status"
      aria-label="Loading"
      data-flicker-spinner=""
      data-essential-motion=""
      className={cn(
        'relative inline-flex size-4 shrink-0 items-center justify-center overflow-hidden',
        className,
      )}
      style={INK}
      {...props}
    >
      <style href="flicker-strip" precedence="default">
        {KEYFRAMES}
      </style>
      {strip ? (
        <AnimatedStrip strip={strip} stripRef={stripRef} />
      ) : (
        <StaticSpinner markup={SPINNERS[index] ?? ''} />
      )}
    </span>
  )
}
