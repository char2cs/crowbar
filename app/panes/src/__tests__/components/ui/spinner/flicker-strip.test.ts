import { describe, expect, it } from 'vitest'
import { buildFlickerStrip } from '@/components/ui/spinner/flicker-strip'

const svg = (body: string, viewBox = '0 0 30 30') =>
  `<svg xmlns="http://www.w3.org/2000/svg" viewBox="${viewBox}" fill="currentColor">${body}</svg>`

type DotLook = { dur?: string; opacity?: string }

const dot = (cx: number, cy: number, values: string | null, look: DotLook = {}) => {
  const { dur = '0.72s', opacity = '0.15' } = look

  return values === null
    ? `<circle cx="${cx}" cy="${cy}" r="2" fill="currentColor" fill-opacity="${opacity}"/>`
    : `<circle cx="${cx}" cy="${cy}" r="2" fill="currentColor" fill-opacity="${opacity}">` +
        `<animate attributeName="fill-opacity" values="${values}" dur="${dur}" calcMode="discrete" repeatCount="indefinite"/>` +
        `</circle>`
}

const parse = (markup: string) => {
  const doc = new DOMParser().parseFromString(markup, 'image/svg+xml')
  const root = doc.documentElement
  expect(root.querySelector('parsererror')).toBeNull()
  return root
}

const dotsOf = (root: Element) =>
  Array.from(root.querySelectorAll('circle')).map((c) => ({
    cx: Number(c.getAttribute('cx')),
    cy: Number(c.getAttribute('cy')),
    r: Number(c.getAttribute('r')),
    fill: c.getAttribute('fill'),
    opacity: c.getAttribute('fill-opacity'),
  }))

function expectedDot(circle: Element, frame: number, width: number) {
  const values = circle.querySelector('animate')?.getAttribute('values')?.split(';')

  return {
    cx: Number(circle.getAttribute('cx')) + frame * width,
    cy: Number(circle.getAttribute('cy')),
    r: Number(circle.getAttribute('r')),
    fill: circle.getAttribute('fill'),
    opacity: values ? values[frame] : circle.getAttribute('fill-opacity'),
  }
}

describe('buildFlickerStrip', () => {
  it('lays the frames out horizontally and drops the SMIL entirely', () => {
    const strip = buildFlickerStrip(svg(dot(3, 3, '1;0.15;1;0.15')))

    expect(strip).not.toBeNull()
    expect(strip!.frames).toBe(4)
    expect(strip!.duration).toBe('0.72s')
    expect(strip!.markup).not.toContain('<animate')

    const root = parse(strip!.markup)
    expect(root.getAttribute('viewBox')).toBe('0 0 120 30')
    expect(dotsOf(root)).toEqual([
      { cx: 3, cy: 3, r: 2, fill: 'currentColor', opacity: '1' },
      { cx: 33, cy: 3, r: 2, fill: 'currentColor', opacity: '0.15' },
      { cx: 63, cy: 3, r: 2, fill: 'currentColor', opacity: '1' },
      { cx: 93, cy: 3, r: 2, fill: 'currentColor', opacity: '0.15' },
    ])
  })

  it('emits every dot in every frame, so no dot is ever painted twice', () => {
    const strip = buildFlickerStrip(svg(dot(3, 3, '1;0.15') + dot(9, 3, null)))

    const dots = dotsOf(parse(strip!.markup))
    expect(dots).toHaveLength(4)
    expect(dots).toEqual([
      { cx: 3, cy: 3, r: 2, fill: 'currentColor', opacity: '1' },
      { cx: 9, cy: 3, r: 2, fill: 'currentColor', opacity: '0.15' },
      { cx: 33, cy: 3, r: 2, fill: 'currentColor', opacity: '0.15' },
      { cx: 39, cy: 3, r: 2, fill: 'currentColor', opacity: '0.15' },
    ])
  })

  it('carries the source root attributes over so currentColor still resolves', () => {
    const root = parse(buildFlickerStrip(svg(dot(3, 3, '1;0.15')))!.markup)
    expect(root.getAttribute('fill')).toBe('currentColor')
  })

  it('is deterministic', () => {
    const source = svg(dot(3, 3, '1;0.15;1') + dot(9, 9, '0.15;1;0.15'))
    expect(buildFlickerStrip(source)).toEqual(buildFlickerStrip(source))
  })

  describe('refuses to bake anything it cannot reproduce exactly', () => {
    const animated = svg(dot(3, 3, '1;0.15'))

    it.each([
      [
        'interpolated (non-discrete) animation',
        animated.replace('calcMode="discrete"', 'calcMode="linear"'),
      ],
      [
        'an animated attribute other than fill-opacity',
        animated.replace('attributeName="fill-opacity"', 'attributeName="r"'),
      ],
      ['a finite repeatCount', animated.replace('repeatCount="indefinite"', 'repeatCount="3"')],
      ['mixed durations', svg(dot(3, 3, '1;0.15') + dot(9, 3, '1;0.15', { dur: '1.08s' }))],
      ['mixed frame counts', svg(dot(3, 3, '1;0.15') + dot(9, 3, '1;0.15;1'))],
      ['markup with nothing animated', svg(dot(3, 3, null))],
      ['an unreadable viewBox', svg(dot(3, 3, '1;0.15'), 'nonsense')],
    ])('rejects %s', (_name, source) => {
      expect(buildFlickerStrip(source)).toBeNull()
    })
  })

  describe('over the real spinner assets', () => {
    const assets = import.meta.glob('/src/components/ui/spinner/spinners/*.svg', {
      eager: true,
      query: '?raw',
      import: 'default',
    }) as Record<string, string>

    const paths = Object.keys(assets).sort()

    it('finds the asset set', () => {
      expect(paths.length).toBeGreaterThan(0)
    })

    it.each(paths)('%s reproduces every frame exactly', (path) => {
      const source = parse(assets[path])
      const sourceDots = Array.from(source.querySelectorAll('circle'))
      const width = Number(source.getAttribute('viewBox')!.split(/\s+/)[2])

      const strip = buildFlickerStrip(assets[path])
      if (!strip) throw new Error(`${path} must be bakeable`)

      const expected = Array.from({ length: strip.frames }, (_, frame) =>
        sourceDots.map((circle) => expectedDot(circle, frame, width)),
      ).flat()

      expect(dotsOf(parse(strip.markup))).toEqual(expected)
    })

    it.each(paths)('%s keeps its loop duration', (path) => {
      const dur = assets[path].match(/dur="([^"]*)"/)![1]
      expect(buildFlickerStrip(assets[path])!.duration).toBe(dur)
    })
  })
})
