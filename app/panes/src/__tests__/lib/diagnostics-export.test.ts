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
    {
      name: 'rejects in the phone app without invoking',
      mobile: true,
      installed: true,
      result: undefined,
      failure: new Error('desktop app'),
      invoked: 0,
    },
    {
      name: 'rejects outside the desktop app instead of invoking nothing',
      mobile: false,
      installed: false,
      result: undefined,
      failure: new Error('desktop app'),
      invoked: 0,
    },
    {
      name: 'resolves the bundle path from the diagnostics_export command',
      mobile: false,
      installed: true,
      result: BUNDLE,
      failure: undefined,
      invoked: 1,
    },
    {
      name: 'propagates command failures so the caller can toast them',
      mobile: false,
      installed: true,
      result: undefined,
      failure: new Error('daemon socket unknown'),
      invoked: 1,
    },
  ])('$name', async ({ mobile, installed, result, failure, invoked }) => {
    platform.mobile = mobile
    if (failure && invoked) invoke.mockRejectedValueOnce(failure)
    if (!failure) invoke.mockResolvedValue(result)
    if (installed) vi.stubGlobal(INTERNALS, { invoke })

    const settled = exportDiagnostics().then(
      (value) => ({ value, error: undefined }),
      (error: Error) => ({ value: undefined, error }),
    )

    const outcome = await settled
    expect(outcome.value).toBe(result)
    expect(outcome.error?.message ?? '').toContain(failure?.message ?? '')
    expect(invoke).toHaveBeenCalledTimes(invoked)
  })
})
