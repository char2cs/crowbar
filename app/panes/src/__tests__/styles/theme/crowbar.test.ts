import { readFile } from 'node:fs/promises'
import { join } from 'node:path'
import { describe, expect, it } from 'vitest'

const readStyle = (name: string) =>
  readFile(join(import.meta.dirname, '../../../styles/theme', name), 'utf8')

const crowbarCss = await readStyle('crowbar.css')
const themeCss = await readStyle('theme.css')

type Declarations = Record<string, string>

function declarations(css: string, selector: RegExp): Declarations {
  const body = css.match(new RegExp(`^${selector.source}\\s*\\{([^{}]*)\\}`, 'm'))?.[1] ?? ''
  const found = [...body.matchAll(/^\s*(--[a-z0-9-]+)\s*:\s*(.+?);\s*$/gm)]
  return Object.fromEntries(found.map(([, name, value]) => [name, value.trim()]))
}

const baseLight = declarations(themeCss, /:root/)
const baseDark = declarations(themeCss, /\.dark/)
const baseDarkIos = declarations(themeCss, /\.dark\[data-platform='ios'\]/)
const controls = declarations(crowbarCss, /\[data-theme='crowbar'\]/)
const lightChrome = declarations(
  crowbarCss,
  /\[data-theme='crowbar'\]:not\(\.dark\):not\(\[data-platform='ios'\]\)/,
)
const linuxLight = declarations(
  crowbarCss,
  /\[data-theme='crowbar'\]\[data-platform='linux'\]:not\(\.dark\)/,
)
const iosSidebarPage = declarations(
  crowbarCss,
  /\[data-theme='crowbar'\]\[data-platform='ios'\]\[data-chrome-page\]:not\(\.dark\)/,
)

const darkPaletteSelectors = (
  themeCss.replace(/\/\*[\s\S]*?\*\//g, '').match(/([^{}]*)\{\s*--background: #1c1c1a;/)?.[1] ?? ''
)
  .split(',')
  .map((selector) => selector.trim())

describe('crowbar.css theme', () => {
  it.each([
    [
      'the control surface to the light background',
      controls['--control-surface'],
      baseLight['--background'],
    ],
    [
      'the control foreground to the light foreground',
      controls['--control-foreground'],
      baseLight['--foreground'],
    ],
    [
      'the light chrome sidebar to the dark sidebar wash',
      lightChrome['--sidebar'],
      baseDark['--sidebar'],
    ],
    [
      'the light chrome background to the dark chrome background',
      lightChrome['--chrome-bg'],
      baseDark['--chrome-bg'],
    ],
    [
      'a touch of the wash through the light chat pane',
      lightChrome['--pane-chrome-bg'],
      'color-mix(in oklch, var(--pane-background) 95%, transparent)',
    ],
    [
      'the Linux light chat pane fill flat',
      linuxLight['--pane-chrome-bg'],
      'var(--pane-background)',
    ],
    ['the light active pane ring to the secondary', baseLight['--pane-accent'], 'var(--secondary)'],
    ['the light active pane ring to 1px', baseLight['--pane-accent-width'], '1px'],
    ['the light inactive pane edge to the border', baseLight['--pane-border'], 'var(--border)'],
    ['the crowbar active pane ring to the brand', lightChrome['--pane-accent'], 'var(--brand)'],
    ['the crowbar active pane ring to 2px', lightChrome['--pane-accent-width'], '2px'],
    [
      'the crowbar inactive pane edge to a recessive grey',
      lightChrome['--pane-border'],
      'oklch(0.55 0 0)',
    ],
    [
      'the phone sidebar pages to the dark sidebar wash',
      iosSidebarPage['--sidebar'],
      baseDark['--sidebar'],
    ],
    [
      'the phone sidebar pages to the opaque iOS chrome',
      iosSidebarPage['--chrome-bg'],
      baseDarkIos['--chrome-bg'],
    ],
  ])('pins %s', (_name, actual, expected) => {
    expect(actual).toBe(expected)
  })

  it.each([
    ['the control block', controls['--pane-background']],
    ['the light chrome block', lightChrome['--pane-background']],
    ['the dark base block', baseDark['--pane-accent']],
  ])('leaves a token undeclared in %s', (_name, actual) => {
    expect(actual).toBeUndefined()
  })

  it.each([
    ["[data-theme='crowbar']:not(.dark) .chrome-surface", true],
    ["[data-theme='crowbar']:not(.dark)[data-chrome-page]", true],
  ])('gives %s the dark palette: %s', (selector, listed) => {
    expect(darkPaletteSelectors.includes(selector)).toBe(listed)
  })

  it('keeps the iOS selector out of the dark palette list', () => {
    expect(darkPaletteSelectors.some((selector) => selector.includes("'ios'"))).toBe(false)
  })
})
