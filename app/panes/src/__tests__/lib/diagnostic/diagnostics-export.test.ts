import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { exportDiagnostics } from '@/lib/diagnostic/diagnostics-export'

const platform = vi.hoisted(() => ({ mobile: false }))
vi.mock('@/lib/bridge/platform', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@/lib/bridge/platform')>()),
  get IS_MOBILE() {
    return platform.mobile
  },
}))

const BUNDLE = '/Users/me/Downloads/crowbar-diagnostics-1.zip'
const INTERNALS = '__TAURI_INTERNALS__'
const invoke = vi.fn()

describe('exportDiagnostics', () => {
  beforeEach(() => invoke.mockReset())

  afterEach(() => {
    platform.mobile = false
    vi.unstubAllGlobals()
  })

  it.each([
    { name: 'in the phone app', mobile: true, stubs: { [INTERNALS]: { invoke } } },
    { name: 'outside the desktop app', mobile: false, stubs: {} },
  ])('rejects $name without invoking', async ({ mobile, stubs }) => {
    platform.mobile = mobile
    Object.entries(stubs).forEach(([name, value]) => vi.stubGlobal(name, value))

    await expect(exportDiagnostics()).rejects.toThrow('desktop app')
    expect(invoke).not.toHaveBeenCalled()
  })

  it.each([
    {
      name: 'resolves the bundle path',
      setup: () => invoke.mockResolvedValue(BUNDLE),
      expected: BUNDLE,
    },
    {
      name: 'propagates command failures so the caller can toast them',
      setup: () => invoke.mockRejectedValueOnce(new Error('daemon socket unknown')),
      expected: new Error('daemon socket unknown'),
    },
  ])('$name', async ({ setup, expected }) => {
    setup()
    vi.stubGlobal(INTERNALS, { invoke })

    await expect(exportDiagnostics().catch((error: unknown) => error)).resolves.toEqual(expected)
    expect(invoke).toHaveBeenCalledTimes(1)
  })
})
