import { afterEach, describe, expect, it, vi } from 'vitest'

import { exportDiagnostics } from '@/lib/diagnostics-export'

const platform = vi.hoisted(() => ({ mobile: false }))
vi.mock('@/utils/platform', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@/utils/platform')>()),
  get IS_MOBILE() {
    return platform.mobile
  },
}))

const BUNDLE = '/Users/me/Downloads/crowbar-diagnostics-1.zip'

interface Case {
  name: string
  mobile: boolean
  invoke: ReturnType<typeof vi.fn> | null
  outcome: 'resolves' | 'rejects'
  value: string | RegExp
}

const CASES: Case[] = [
  {
    name: 'rejects in the phone app without invoking',
    mobile: true,
    invoke: vi.fn(),
    outcome: 'rejects',
    value: /desktop app/,
  },
  {
    name: 'rejects outside the desktop app instead of invoking nothing',
    mobile: false,
    invoke: null,
    outcome: 'rejects',
    value: /desktop app/,
  },
  {
    name: 'resolves the bundle path from the diagnostics_export command',
    mobile: false,
    invoke: vi.fn().mockResolvedValue(BUNDLE),
    outcome: 'resolves',
    value: BUNDLE,
  },
  {
    name: 'propagates command failures so the caller can toast them',
    mobile: false,
    invoke: vi.fn().mockRejectedValue(new Error('daemon socket unknown')),
    outcome: 'rejects',
    value: 'daemon socket unknown',
  },
]

describe('exportDiagnostics', () => {
  afterEach(() => {
    platform.mobile = false
    vi.unstubAllGlobals()
  })

  it.each(CASES)('$name', async ({ mobile, invoke, outcome, value }) => {
    platform.mobile = mobile
    if (invoke) vi.stubGlobal('__TAURI_INTERNALS__', { invoke })
    const result = expect(exportDiagnostics())
    await (outcome === 'resolves' ? result.resolves.toBe(value) : result.rejects.toThrow(value))
    if (mobile) expect(invoke).not.toHaveBeenCalled()
  })

  it('invokes the diagnostics_export command', async () => {
    const invoke = vi.fn().mockResolvedValue(BUNDLE)
    vi.stubGlobal('__TAURI_INTERNALS__', { invoke })
    await exportDiagnostics()
    expect(invoke).toHaveBeenCalledWith('diagnostics_export', undefined)
  })
})
