import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { resolveTerminalFont } from '@/features/terminal/lib/xterm/resolve-font'

function installFonts(available: Set<string>) {
  const check = (spec: string) => {
    const quoted = spec.match(/"([^"]+)"/)
    return quoted ? available.has(quoted[1]) : false
  }
  Object.defineProperty(document, 'fonts', {
    configurable: true,
    value: { load: vi.fn(async () => {}), check },
  })
}

describe('resolveTerminalFont', () => {
  let available: Set<string>

  beforeEach(() => {
    available = new Set()
    installFonts(available)
  })

  afterEach(() => {
    vi.restoreAllMocks()
  })

  it('keeps the configured font first and adds Nerd Font glyph fallbacks', async () => {
    available.add('Geist Mono Variable')
    const fontFamily = await resolveTerminalFont('Geist Mono Variable', 14)

    expect(fontFamily.startsWith('"Geist Mono Variable",')).toBe(true)
    expect(fontFamily).toContain('"Symbols Nerd Font Mono"')
    expect(fontFamily).toContain('"MesloLGS NF"')
    expect(fontFamily).toMatch(/,\s*monospace$/)
  })

  it('deduplicates existing fallback lists without quoting CSS generic families', async () => {
    available.add('Geist Mono Variable')
    const fontFamily = await resolveTerminalFont(
      '"Geist Mono Variable", "Symbols Nerd Font Mono", monospace',
      14,
    )

    expect(fontFamily.match(/"Symbols Nerd Font Mono"/g)).toHaveLength(1)
    expect(fontFamily).toContain('"Geist Mono Variable"')
    expect(fontFamily).toMatch(/,\s*monospace$/)
    expect(fontFamily).not.toContain('"monospace"')
  })

  it.each([
    [
      'keeps a variable font as-is instead of mapping to its static cut',
      'Geist Mono Variable',
      ['Geist Mono', 'Geist Mono Variable'],
    ],
    ['resolves a variable font that loads', 'Geist Mono Variable', ['Geist Mono Variable']],
    ['resolves a non-variable font that loads', 'Geist Mono', ['Geist Mono']],
  ])('%s', async (_case, font, installed) => {
    installed.forEach((name) => available.add(name))
    const result = await resolveTerminalFont(font, 14)

    expect(result.startsWith(`"${font}",`)).toBe(true)
  })

  it('uses the platform fallback when nothing loads', async () => {
    const result = await resolveTerminalFont('Nonexistent Font Variable', 14)

    expect(result).toMatch(/,\s*monospace$/)
  })
})
