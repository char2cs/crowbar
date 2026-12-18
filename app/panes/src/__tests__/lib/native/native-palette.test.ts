import { afterEach, describe, expect, it } from 'vitest'
import { readNativePalette } from '@/lib/native/native-palette'

type NativePalette = ReturnType<typeof readNativePalette>

function styleSheet(css: string) {
  const style = document.createElement('style')
  style.textContent = css
  document.head.append(style)
  return style
}

const PAGE =
  ':root { --background: #fcfcfa; --muted: #f1f0ea; --foreground: #1b1b19; --muted-foreground: #666666; --brand-light: #606c38; --brand-dark: #98a86a; }'
const CHROME_SURFACE =
  '.chrome-surface { --foreground: #f2f0ea; --primary: #98a86a; --primary-foreground: #1b1b19; }'
const CONTROLS = ':root, .chrome-surface { --control-surface: var(--background); }'

afterEach(() => {
  document.head.replaceChildren()
})

const SIDEBAR_PALETTE = { text: '#f2f0ea', brand: '#98a86a', brandText: '#1b1b19' }

const PALETTE_CASES: Array<[string, string, (palette: NativePalette) => unknown, unknown]> = [
  [
    'reads the sidebar palette from the chrome surface, with the raised control colours',
    PAGE + CHROME_SURFACE + CONTROLS,
    (palette) => palette.sidebar,
    SIDEBAR_PALETTE,
  ],
  [
    'has no sidebar palette where the sidebar keeps the plain chrome, as in Frosted light',
    PAGE + CONTROLS,
    (palette) => palette.sidebar,
    null,
  ],
  [
    'sends every colour as one the phone parses, whatever CSS function the theme wrote it in',
    PAGE + ':root { --muted: hsl(60 20% 50%); --muted-foreground: rebeccapurple; }',
    (palette) => ({ raised: palette.raised, secondaryText: palette.secondaryText }),
    { raised: '#999966', secondaryText: '#663399' },
  ],
  [
    'reads the page palette from the root',
    PAGE,
    (palette) => ({ surface: palette.surface, text: palette.text, brandDark: palette.brandDark }),
    { surface: '#fcfcfa', text: '#1b1b19', brandDark: '#98a86a' },
  ],
]

describe('readNativePalette', () => {
  it.each(PALETTE_CASES)('%s', (_name, css, project, expected) => {
    styleSheet(css)
    expect(project(readNativePalette())).toEqual(expected)
  })

  it('leaves no probe in the document', () => {
    styleSheet(PAGE + CHROME_SURFACE + CONTROLS)
    readNativePalette()
    expect(document.querySelector('.chrome-surface')).toBeNull()
  })
})
