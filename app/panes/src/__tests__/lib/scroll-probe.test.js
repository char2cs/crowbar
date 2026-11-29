/* global document -- the test builds the page the script walks */
import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import source from '@/lib/scroll-probe.js?raw'

const probe = () => (0, eval)(`(${source})(10,20)`)
const $ = (selector) => document.querySelector(selector)
const BOTH = { back: true, ahead: true }

function under(element, root = document) {
  Object.defineProperty(root, 'elementFromPoint', { configurable: true, value: () => element })
}

function size(element, [content, view, offset], axis) {
  const [full, shown, at] =
    axis === 'x'
      ? ['scrollWidth', 'clientWidth', 'scrollLeft']
      : ['scrollHeight', 'clientHeight', 'scrollTop']
  Object.defineProperties(element, {
    [full]: { configurable: true, value: content },
    [shown]: { configurable: true, value: view },
    [at]: { configurable: true, value: offset },
  })
}

beforeEach(() => {
  document.body.innerHTML = ''
  document.body.removeAttribute('style')
  Object.defineProperty(document, 'scrollingElement', {
    configurable: true,
    value: document.documentElement,
  })
  size(document.documentElement, [100, 100, 0], 'x')
  size(document.documentElement, [100, 100, 0], 'y')
})

afterEach(() => {
  Reflect.deleteProperty(document, 'elementFromPoint')
  Reflect.deleteProperty(document, 'scrollingElement')
})

describe('scroll probe', () => {
  it('finds nothing to scroll and no handle on still content', () => {
    document.body.innerHTML = '<p>text</p>'
    under($('p'))
    expect(probe()).toEqual({ handle: false, x: null, y: null })
  })

  it('answers nothing for a point with no element', () => {
    under(null)
    expect(probe()).toBeNull()
  })

  it('sees the handle an element sits in', () => {
    document.body.innerHTML = '<header data-swipe="handle"><b>title</b></header>'
    under($('b'))
    expect(probe()).toMatchObject({ handle: true })
  })

  it.each([
    [0, { back: false, ahead: true }],
    [100, BOTH],
    [200, { back: true, ahead: false }],
  ])('reports which way a code block at %i can still move', (offset, expected) => {
    document.body.innerHTML = '<pre style="overflow-x: auto"><code>wide</code></pre>'
    size($('pre'), [300, 100, offset], 'x')
    under($('code'))
    expect(probe()).toEqual({ handle: false, x: expected, y: null })
  })

  it('ignores content that is clipped or does not overflow', () => {
    document.body.innerHTML =
      '<div id="clipped" style="overflow-y: hidden"><div id="fits" style="overflow-y: auto">a</div></div>'
    size($('#clipped'), [300, 100, 0], 'y')
    size($('#fits'), [100, 100, 0], 'y')
    under($('#fits'))
    expect(probe()).toMatchObject({ y: null })
  })

  it('can move a way any scroller under the point can', () => {
    document.body.innerHTML =
      '<div id="outer" style="overflow-y: scroll"><div id="inner" style="overflow-y: auto">a</div></div>'
    size($('#outer'), [300, 100, 0], 'y')
    size($('#inner'), [300, 100, 200], 'y')
    under($('#inner'))
    expect(probe()).toMatchObject({ x: null, y: BOTH })
  })

  it.each(['<iframe></iframe>', '<div data-swipe="keep"><canvas></canvas></div>'])(
    'keeps both axes over %s',
    (markup) => {
      document.body.innerHTML = markup
      under($('canvas') ?? $('iframe'))
      expect(probe()).toEqual({ handle: false, x: BOTH, y: BOTH })
    },
  )

  it('walks into a shadow root and back out of it', () => {
    document.body.innerHTML = '<div data-swipe="handle"><section></section></div>'
    const shadow = $('section').attachShadow({ mode: 'open' })
    shadow.innerHTML = '<div style="overflow-x: auto"><span>diff</span></div>'
    size(shadow.querySelector('div'), [300, 100, 0], 'x')
    under(shadow.querySelector('span'), shadow)
    under($('section'))
    expect(probe()).toEqual({ handle: true, x: { back: false, ahead: true }, y: null })
  })

  it('stays on a shadow host whose root has nothing at the point', () => {
    document.body.innerHTML = '<section data-swipe="handle"></section>'
    under($('section'), $('section').attachShadow({ mode: 'open' }))
    under($('section'))
    expect(probe()).toMatchObject({ handle: true })
  })

  it('counts a scrolling document unless the body clips it', () => {
    document.body.innerHTML = '<p>long</p>'
    size(document.documentElement, [300, 100, 0], 'y')
    under($('p'))
    expect(probe()).toMatchObject({ y: { back: false, ahead: true } })
    document.body.setAttribute('style', 'overflow-y: hidden')
    expect(probe()).toMatchObject({ y: null })
  })
})
