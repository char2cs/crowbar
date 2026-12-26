import { afterEach, describe, expect, it, vi } from 'vitest'
import { SystemThemeSync } from '@/features/settings/lib/appearance/system-theme-sync'

afterEach(() => vi.unstubAllGlobals())

function stubMediaQuery() {
  const query = { addEventListener: vi.fn(), removeEventListener: vi.fn() }
  vi.stubGlobal(
    'matchMedia',
    vi.fn(() => query),
  )
  return query
}

describe('SystemThemeSync', () => {
  it('listens for system changes only in system mode', () => {
    const query = stubMediaQuery()
    const onChange = vi.fn()
    new SystemThemeSync().sync('system', onChange)

    expect(query.addEventListener).toHaveBeenCalledWith('change', onChange)
  })

  it.each(['light', 'dark'] as const)('does not listen in %s mode', (mode) => {
    const query = stubMediaQuery()
    new SystemThemeSync().sync(mode, vi.fn())

    expect(query.addEventListener).not.toHaveBeenCalled()
  })

  it('drops the previous listener when the mode changes', () => {
    const query = stubMediaQuery()
    const onChange = vi.fn()
    const sync = new SystemThemeSync()
    sync.sync('system', onChange)

    sync.sync('light', onChange)

    expect(query.removeEventListener).toHaveBeenCalledWith('change', onChange)
  })

  it('does nothing without matchMedia', () => {
    vi.stubGlobal('matchMedia', undefined)

    expect(() => new SystemThemeSync().sync('system', vi.fn())).not.toThrow()
  })
})
