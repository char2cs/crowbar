import { render } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { Button } from '@/components/ui/button/button'
import { buttonVariants } from '@/components/ui/button/button-variants'
import { FlickerSpinner } from '@/components/ui/spinner/flicker-spinner'
import { buildFlickerStrip } from '@/components/ui/spinner/flicker-strip'

vi.mock('@/components/ui/spinner/flicker-strip', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@/components/ui/spinner/flicker-strip')>()

  return { buildFlickerStrip: vi.fn(actual.buildFlickerStrip) }
})

const FIRST_SPINNER = 0
const LAST_SPINNER = 0.999
const HOST_SIZING_OPT_OUT = '[class*="size-"]'

beforeEach(() => {
  vi.spyOn(Math, 'random').mockReturnValue(FIRST_SPINNER)
})

afterEach(() => {
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
})

const ASSETS = import.meta.glob('/src/components/ui/spinner/spinners/*.svg', {
  eager: true,
  query: '?raw',
  import: 'default',
}) as Record<string, string>

describe('FlickerSpinner', () => {
  it('inlines a sprite strip whose dots inherit currentColor', () => {
    const { container } = render(<FlickerSpinner />)
    const svg = container.querySelector('svg')
    expect(svg).not.toBeNull()
    expect(svg!.querySelector('[fill="currentColor"]')).not.toBeNull()
    expect(svg!.querySelector('animate')).toBeNull()
  })

  it('plays the strip with a stepped transform, one step per frame', () => {
    const { container } = render(<FlickerSpinner />)
    const strip = container.querySelector<HTMLElement>('[style*="flicker-strip"]')
    expect(strip).not.toBeNull()

    const frames = Number(strip!.style.width.replace('%', '')) / 100
    expect(Number.isInteger(frames)).toBe(true)
    expect(frames).toBeGreaterThan(1)

    const baked = Object.values(ASSETS)
      .map((source) => buildFlickerStrip(source))
      .find((s) => s && s.frames === frames && strip!.style.animation.includes(s.duration))
    expect(baked, 'the rendered strip must correspond to a real asset').toBeTruthy()

    expect(strip!.style.animation).toContain(`steps(${frames})`)
    expect(strip!.style.animation).toContain('infinite')
  })

  it('clips the strip to a single frame', () => {
    const { getByRole } = render(<FlickerSpinner />)
    expect(getByRole('status').className).toContain('overflow-hidden')
  })

  it('EVERY spinner asset animates and uses currentColor', () => {
    const paths = Object.keys(ASSETS)
    expect(paths.length).toBeGreaterThan(0)
    for (const path of paths) {
      expect(ASSETS[path], `${path} must contain an <animate> element`).toContain('<animate')
      expect(ASSETS[path], `${path} must paint with currentColor`).toContain('currentColor')
    }
  })

  it('EVERY spinner asset can be baked into a strip', () => {
    for (const path of Object.keys(ASSETS)) {
      expect(buildFlickerStrip(ASSETS[path]), `${path} must be bakeable`).not.toBeNull()
    }
  })

  it('exposes a status role and honours className sizing', () => {
    const { getByRole } = render(<FlickerSpinner className="size-3.5" />)
    expect(getByRole('status').className).toContain('size-3.5')
  })

  it.each(['size-4', 'size-4 text-primary', 'size-3 text-muted-foreground'])(
    'paints in the color of the words around it when its caller asks for %s',
    (className) => {
      const { getByRole } = render(
        <p style={{ color: 'rgb(1, 2, 3)', ['--foreground' as string]: 'rgb(9, 9, 9)' }}>
          <FlickerSpinner className={className} /> Loading messages…
        </p>,
      )
      expect(getComputedStyle(getByRole('status')).color).toBe('rgb(1, 2, 3)')
    },
  )

  it('has an accessible loading label', () => {
    const { getByRole } = render(<FlickerSpinner />)
    expect(getByRole('status')).toHaveAttribute('aria-label', 'Loading')
  })

  it('marks itself for call sites to assert on', () => {
    const { getByRole } = render(<FlickerSpinner />)
    expect(getByRole('status')).toHaveAttribute('data-flicker-spinner')
  })

  it('renders the frames of a real captured spinner, in order', () => {
    const { container } = render(<FlickerSpinner />)
    const rendered = container.querySelector('svg')!.outerHTML

    const knownOuterHtml = new Set(
      Object.values(ASSETS).map((source) => {
        const probe = document.createElement('div')
        probe.innerHTML = buildFlickerStrip(source)!.markup
        return probe.querySelector('svg')!.outerHTML
      }),
    )

    expect(knownOuterHtml.has(rendered)).toBe(true)
  })

  it('ships the keyframes it plays, with both ends stated', () => {
    const { container } = render(<FlickerSpinner />)
    const strip = container.querySelector<HTMLElement>('[style*="flicker-strip"]')!
    const played = [...document.styleSheets]
      .flatMap((sheet) => [...sheet.cssRules])
      .filter((rule): rule is CSSKeyframesRule => 'name' in rule)
      .find((rule) => strip.style.animation.split(' ').includes(rule.name))

    expect(played, 'the strip animation must name real keyframes').toBeTruthy()
    expect(
      [...played!.cssRules].map((frame) => {
        const { keyText, style } = frame as CSSKeyframeRule
        return [keyText, style.transform]
      }),
    ).toEqual([
      ['0%', 'translateX(0)'],
      ['100%', 'translateX(-100%)'],
    ])
  })
})

type Observed = { target: Element; callback: IntersectionObserverCallback }

function notify({ target, callback }: Observed, { isIntersecting }: { isIntersecting: boolean }) {
  callback([{ target, isIntersecting } as IntersectionObserverEntry], {} as IntersectionObserver)
}

const installObserver = () => {
  const observed: Observed[] = []
  const disconnected: IntersectionObserverCallback[] = []
  class FakeObserver {
    constructor(private callback: IntersectionObserverCallback) {}
    observe(target: Element) {
      observed.push({ target, callback: this.callback })
    }
    disconnect() {
      disconnected.push(this.callback)
    }
    unobserve() {}
    takeRecords() {
      return []
    }
  }
  vi.stubGlobal('IntersectionObserver', FakeObserver)
  return {
    observed,
    disconnected,
    report: (isIntersecting: boolean) =>
      observed.forEach((entry) => notify(entry, { isIntersecting })),
  }
}

const stripOf = (container: HTMLElement) =>
  container.querySelector<HTMLElement>('[style*="flicker-strip"]')!

describe('FlickerSpinner when the asset cannot be baked', () => {
  it('falls back to inlining the SMIL asset', () => {
    vi.mocked(buildFlickerStrip).mockImplementationOnce(() => null)
    vi.spyOn(Math, 'random').mockReturnValue(LAST_SPINNER)

    const { container, getByRole } = render(<FlickerSpinner />)
    const svg = container.querySelector('svg')

    expect(getByRole('status', { name: 'Loading' })).toBeInTheDocument()
    expect(svg?.querySelector('animate')).not.toBeNull()
    expect(svg?.querySelector('[fill="currentColor"]')).not.toBeNull()
  })

  it('still exposes the marker and the reduced-motion exemption', () => {
    const { getByRole } = render(<FlickerSpinner />)

    expect(getByRole('status')).toHaveAttribute('data-flicker-spinner')
    expect(getByRole('status')).toHaveAttribute('data-essential-motion')
  })
})

describe('FlickerSpinner inside a themed host', () => {
  it('carries the size opt-out the host sizing rules key off', () => {
    const { container } = render(
      <Button>
        <FlickerSpinner />
      </Button>,
    )
    const svg = container.querySelector('[data-flicker-spinner] svg')

    expect(svg?.matches(HOST_SIZING_OPT_OUT)).toBe(true)
  })

  it('bakes the opt-out into the strip markup itself, not the call site', () => {
    const strip = buildFlickerStrip(
      '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 30 30" fill="currentColor">' +
        '<circle cx="15" cy="15" r="3" fill-opacity="0.15">' +
        '<animate attributeName="fill-opacity" values="0.15;1;0.15" dur="0.18s" ' +
        'calcMode="discrete" repeatCount="indefinite"/>' +
        '</circle></svg>',
    )
    const el = document.createElement('div')
    el.innerHTML = strip?.markup ?? ''

    expect(el.firstElementChild?.matches(HOST_SIZING_OPT_OUT)).toBe(true)
  })

  it('keeps the strip stretched rather than square', () => {
    const { container } = render(<FlickerSpinner />)
    const svg = container.querySelector('[data-flicker-spinner] svg')
    const [, , w, h] = (svg?.getAttribute('viewBox') ?? '').split(/\s+/).map(Number)

    expect(w).toBeGreaterThan(h)
    expect(svg?.getAttribute('width')).toBeNull()
    expect(svg?.getAttribute('height')).toBeNull()
  })

  it('cancels the unconditional horizontal margin those hosts also apply', () => {
    const { container } = render(<FlickerSpinner />)
    const strip = container.querySelector('[data-flicker-spinner] > span')

    expect(buttonVariants()).toContain('[&_svg]:-mx-0.5')
    expect(strip?.className).toContain('[&>svg]:mx-0!')
  })
})

describe('FlickerSpinner off-screen gating', () => {
  it('runs until told otherwise and observes the spinner box', () => {
    const observer = installObserver()
    const { container, getByRole } = render(<FlickerSpinner />)

    expect(stripOf(container).style.animationPlayState).not.toBe('paused')
    expect(observer.observed).toHaveLength(1)
    expect(observer.observed[0].target).toBe(getByRole('status'))
  })

  it.each([
    [false, 'paused'],
    [true, 'running'],
  ])('sets the play state when visibility is %s', (visible, state) => {
    const observer = installObserver()
    const { container } = render(<FlickerSpinner />)

    observer.report(visible)

    expect(stripOf(container).style.animationPlayState).toBe(state)
    expect(stripOf(container).hasAttribute('data-running')).toBe(visible)
  })

  it('disconnects on unmount', () => {
    const observer = installObserver()
    const { unmount } = render(<FlickerSpinner />)

    unmount()

    expect(observer.disconnected).toHaveLength(1)
  })

  it('renders normally where IntersectionObserver is unavailable', () => {
    vi.stubGlobal('IntersectionObserver', undefined)
    const { container, getByRole } = render(<FlickerSpinner />)

    expect(getByRole('status', { name: 'Loading' })).toBeInTheDocument()
    expect(stripOf(container).style.animationPlayState).not.toBe('paused')
  })
})
