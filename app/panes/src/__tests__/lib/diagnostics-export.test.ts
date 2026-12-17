import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { exportDiagnostics } from '@/lib/diagnostics-export'

const platform = vi.hoisted(() => ({ mobile: false }))
vi.mock('@/utils/platform', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@/utils/platform')>()),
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
    { name: 'in the phone app', mobile: true, internals: { invoke } },
    { name: 'outside the desktop app', mobile: false, internals: undefined },
  ])('rejects $name without invoking', async ({ mobile, internals }) => {
    platform.mobile = mobile
    vi.stubGlobal(INTERNALS, internals)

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
