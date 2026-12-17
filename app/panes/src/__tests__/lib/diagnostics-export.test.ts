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

  it('rejects in the phone app without invoking', async () => {
    platform.mobile = true
    vi.stubGlobal(INTERNALS, { invoke })

    await expect(exportDiagnostics()).rejects.toThrow('desktop app')
    expect(invoke).not.toHaveBeenCalled()
  })

  it('rejects outside the desktop app instead of invoking nothing', async () => {
    await expect(exportDiagnostics()).rejects.toThrow('desktop app')
    expect(invoke).not.toHaveBeenCalled()
  })

  it('resolves the bundle path from the diagnostics_export command', async () => {
    invoke.mockResolvedValue(BUNDLE)
    vi.stubGlobal(INTERNALS, { invoke })

    await expect(exportDiagnostics()).resolves.toBe(BUNDLE)
    expect(invoke).toHaveBeenCalledTimes(1)
  })

  it('propagates command failures so the caller can toast them', async () => {
    invoke.mockRejectedValueOnce(new Error('daemon socket unknown'))
    vi.stubGlobal(INTERNALS, { invoke })

    await expect(exportDiagnostics()).rejects.toThrow('daemon socket unknown')
    expect(invoke).toHaveBeenCalledTimes(1)
  })
})
