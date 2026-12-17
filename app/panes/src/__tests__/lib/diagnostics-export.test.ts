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

const installInvoke = () => vi.stubGlobal(INTERNALS, { invoke })

describe('exportDiagnostics', () => {
  beforeEach(() => invoke.mockReset())

  afterEach(() => {
    platform.mobile = false
    vi.unstubAllGlobals()
  })

  it('rejects in the phone app without invoking', async () => {
    platform.mobile = true
    installInvoke()
    await expect(exportDiagnostics()).rejects.toThrow(/desktop app/)
    expect(invoke).not.toHaveBeenCalled()
  })

  it('rejects outside the desktop app instead of invoking nothing', async () => {
    await expect(exportDiagnostics()).rejects.toThrow(/desktop app/)
  })

  it('resolves the bundle path from the diagnostics_export command', async () => {
    invoke.mockResolvedValue(BUNDLE)
    installInvoke()
    await expect(exportDiagnostics()).resolves.toBe(BUNDLE)
    expect(invoke).toHaveBeenCalledWith('diagnostics_export', undefined)
  })

  it('propagates command failures so the caller can toast them', async () => {
    invoke.mockRejectedValueOnce(new Error('daemon socket unknown'))
    installInvoke()
    await expect(exportDiagnostics()).rejects.toThrow('daemon socket unknown')
  })
})
