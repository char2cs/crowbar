import { readdir, readFile } from 'node:fs/promises'
import { resolve } from 'node:path'
import { cleanup, render } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { ProviderIcon } from '@/components/ui/chat/provider-icon'

afterEach(cleanup)

function renderIcon(svg: string): HTMLElement {
  const { container } = render(<ProviderIcon svg={svg} />)
  const host = container.querySelector<HTMLElement>('[data-provider-icon]')
  if (!host) throw new Error('ProviderIcon rendered no host span')
  return host
}

const ACTIVE_TAGS = [
  'script',
  'foreignobject',
  'iframe',
  'img',
  'object',
  'embed',
  'style',
  'use',
  'animate',
  'set',
  'animatemotion',
  'animatetransform',
  'image',
  'a',
  'switch',
  'math',
]

function expectInertAttribute(tag: string, attribute: Attr): void {
  const name = attribute.localName.toLowerCase()
  const value = attribute.value.replace(/\s/g, '').toLowerCase()
  expect(name.startsWith('on'), `${tag}[${name}] event handler survived`).toBe(false)
  expect(name, `${tag}[style] survived`).not.toBe('style')
  expect(value, `${tag}[${name}] script/data URL survived`).not.toMatch(/javascript:|data:/)
  if (name === 'href') expect(value.startsWith('#'), `${tag}[${name}]=${value}`).toBe(true)
  expect(value, `${tag}[${name}] external url() survived`).not.toMatch(/url\((?!['"]?#)/)
}

function expectInert(host: HTMLElement): void {
  for (const element of host.querySelectorAll('*')) {
    const tag = element.localName.toLowerCase()
    expect(ACTIVE_TAGS, `<${tag}> survived`).not.toContain(tag)
    for (const attribute of element.attributes) expectInertAttribute(tag, attribute)
  }
}

const HOSTILE: Array<[string, string]> = [
  ['trailing <img onerror>', '<svg viewBox="0 0 1 1"></svg><img src=x onerror="window.__pwned=1">'],
  ['<script>', '<svg viewBox="0 0 1 1"><script>window.__pwned=1</script></svg>'],
  [
    '<foreignObject><iframe>',
    '<svg><foreignObject><iframe src="https://evil.example/"></iframe></foreignObject></svg>',
  ],
  ['onload on the root', '<svg onload="window.__pwned=1"><path d="M0 0"/></svg>'],
  ['onclick on a shape', '<svg><path d="M0 0" onclick="window.__pwned=1"/></svg>'],
  ['javascript: href', '<svg><a href="javascript:window.__pwned=1"><path d="M0 0"/></a></svg>'],
  [
    'data: xlink:href',
    '<svg xmlns:xlink="http://www.w3.org/1999/xlink"><linearGradient id="g" xlink:href="data:image/svg+xml,&lt;svg onload=alert(1)&gt;"/></svg>',
  ],
  ['external <use href>', '<svg><use href="https://evil.example/x.svg#a"/></svg>'],
  [
    'external gradient href',
    '<svg><linearGradient id="g" href="https://evil.example/x.svg#a"/></svg>',
  ],
  ['external paint url()', '<svg><path d="M0 0" fill="url(https://evil.example/x.svg#p)"/></svg>'],
  [
    '<animate> rewriting href',
    '<svg><a><animate attributeName="href" values="javascript:alert(1)"/><text>x</text></a></svg>',
  ],
  ['<set> rewriting href', '<svg><set attributeName="href" to="javascript:alert(1)"/></svg>'],
  ['<style> @import', '<svg><style>@import url(https://evil.example/x.css);</style></svg>'],
  ['style attribute', '<svg><path d="M0 0" style="background:url(https://evil.example/)"/></svg>'],
  [
    'mXSS: <p><style> inside svg',
    '<svg><p><style><a title="</style><img src onerror=alert(1)>"></a></style></p></svg>',
  ],
  [
    'mXSS: CDATA in <desc>',
    '<svg><desc><![CDATA[</desc><script>window.__pwned=1</script>]]></desc></svg>',
  ],
  [
    'mXSS: math/mglyph namespace confusion',
    '<svg><math><mtext><table><mglyph><style><!--</style><img title="--&gt;&lt;img src=1 onerror=alert(1)&gt;">',
  ],
  [
    '<image> external load',
    '<svg><image href="https://evil.example/track.png" width="1" height="1"/></svg>',
  ],
]

describe('ProviderIcon', () => {
  it.each(HOSTILE)('renders nothing active for %s', (_label, svg) => {
    expectInert(renderIcon(svg))
  })

  it('keeps a same-document gradient reference and the paint that uses it', () => {
    const host = renderIcon(
      '<svg viewBox="0 0 24 24"><defs><linearGradient id="g"><stop offset="0" stop-color="#000"/></linearGradient><linearGradient id="h" href="#g"/></defs><path d="M0 0h24v24H0z" fill="url(#h)"/></svg>',
    )
    expect(host.querySelector('#h')?.getAttribute('href')).toBe('#g')
    expect(host.querySelector('path')?.getAttribute('fill')).toBe('url(#h)')
  })

  it('renders an empty host, never the raw string, when nothing safe is left', () => {
    for (const svg of ['', 'not markup at all <', '<img src=x onerror="window.__pwned=1">']) {
      const host = renderIcon(svg)
      expect(host.innerHTML, JSON.stringify(svg)).toBe('')
    }
  })

  it('cannot restyle the app around it through class or style hooks', () => {
    const host = renderIcon('<svg class="fixed inset-0 z-50"><path d="M0 0" class="x"/></svg>')
    expect(host.querySelector('[class]')).toBeNull()
  })

  it('renders an empty host instead of throwing when the icon nests too deep to serialise', () => {
    const serialise = vi.spyOn(Element.prototype, 'outerHTML', 'get').mockImplementation(() => {
      throw new RangeError('Maximum call stack size exceeded')
    })
    try {
      const svg = '<svg viewBox="0 0 3 3"><path d="M2 2"/></svg>'
      expect(renderIcon(svg).innerHTML).toBe('')
      expect(renderIcon(svg).innerHTML).toBe('')
      expect(
        serialise,
        'a failed icon is cached, not re-sanitised per render',
      ).toHaveBeenCalledTimes(1)
    } finally {
      serialise.mockRestore()
    }
  })

  it('renders an empty host instead of throwing when sanitising fails', () => {
    const parse = vi.spyOn(DOMParser.prototype, 'parseFromString').mockImplementation(() => {
      throw new Error('parser exploded')
    })
    try {
      expect(renderIcon('<svg viewBox="0 0 2 2"><path d="M1 1"/></svg>').innerHTML).toBe('')
    } finally {
      parse.mockRestore()
    }
  })
})

const DESCRIPTOR_DIR = resolve(
  import.meta.dirname,
  '../../../../../../../api/internal/engine/agent/descriptor/descriptors',
)

async function shippedIcons(): Promise<Array<[string, string]>> {
  const names = (await readdir(DESCRIPTOR_DIR)).filter((name) => name.endsWith('.yaml'))
  const sources = await Promise.all(
    names.map((name) => readFile(resolve(DESCRIPTOR_DIR, name), 'utf8')),
  )

  return names.flatMap((name, index): Array<[string, string]> => {
    const match = /^icon: '(.*)'$/m.exec(sources[index])

    return match?.[1] ? [[name, match[1].replace(/''/g, "'")]] : []
  })
}

const SHAPES = 'path, circle, ellipse, line, polyline, polygon, rect'

const icons = await shippedIcons()

describe('ProviderIcon with the shipped descriptor icons', () => {
  it('finds the shipped icons (so the cases below are not vacuous)', () => {
    expect(icons.map(([name]) => name)).toEqual(
      expect.arrayContaining(['claude.yaml', 'codex.yaml']),
    )
  })

  it.each(icons)('%s keeps its svg root, viewBox and every shape', (_name, svg) => {
    const original = new DOMParser().parseFromString(svg, 'image/svg+xml').documentElement
    const host = renderIcon(svg)
    const root = host.firstElementChild
    expect(root?.localName).toBe('svg')
    expect(root?.getAttribute('viewBox')).toBe(original.getAttribute('viewBox'))
    expect(root?.getAttribute('fill')).toBe(original.getAttribute('fill'))
    expect(host.querySelectorAll(SHAPES)).toHaveLength(original.querySelectorAll(SHAPES).length)
    expect(host.querySelectorAll(SHAPES).length).toBeGreaterThan(0)
    expect(host.querySelector('path')?.getAttribute('d')).toBe(
      original.querySelector('path')?.getAttribute('d'),
    )
  })
})
