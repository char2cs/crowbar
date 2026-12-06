import { render } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { FlickerSpinner } from '@/components/ui/flicker-spinner'
import { buildFlickerStrip } from '@/components/ui/flicker-strip'

const ASSETS = import.meta.glob('/src/components/ui/spinners/*.svg', {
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
    expect(strip!.style.willChange).toBe('transform')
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
    'paints in its surface foreground when its caller asks for %s',
    (className) => {
      const { getByRole } = render(<FlickerSpinner className={className} />)
      expect(getByRole('status').style.color).toBe('var(--foreground)')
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

  // PLATFORM: WebKit drops steps() from an implicit start frame at the next colour change.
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
