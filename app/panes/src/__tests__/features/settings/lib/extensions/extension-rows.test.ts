import { describe, expect, it } from 'vitest'
import { extensionRows } from '@/features/settings/lib/extensions/extension-rows'
import { extensionRecord, grantOf } from '@/__tests__/__fixtures__/daemon/extension-daemon'

const rows = (
  patch: Record<string, unknown> = {},
  grants = [grantOf('git', 'process:git')],
  failures: Record<string, string> = {},
) =>
  extensionRows(
    { records: [extensionRecord('git', patch)], grants, names: {} },
    failures,
    'build-box',
  )
const row = (...args: Parameters<typeof rows>) => rows(...args)[0]

describe('extensionRows', () => {
  it.each([
    [{ state: 'crashed', reason: 'boom' }, 'error', 'Crashed: boom'],
    [{ state: 'queue-failed', reason: 'no disk' }, 'error', 'queue-failed: no disk'],
    [{ state: 'needs-newer-crowbar' }, 'warning', 'Needs a newer Crowbar'],
    [{ state: 'backoff' }, 'pending', 'Restarting'],
    [{ state: 'running' }, 'success', 'On'],
    [{ state: 'idle' }, 'success', 'On'],
    [{ state: 'off', reason: 'no space left' }, 'error', 'Off: no space left'],
    [{ state: 'later' }, 'plain', 'Off'],
  ])('words the state of %o', (patch, tone, text) => {
    expect(row(patch).state).toEqual({ tone, text })
  })

  it.each([
    ['disabled', 'needs-approval', true],
    ['disabled', 'approved', false],
    ['enabled', 'needs-approval', false],
  ])('asks for review when %s with a %s grant: %s', (desired, state, needsReview) => {
    expect(row({ desired }, [grantOf('git', 'mcp', state)]).needsReview).toBe(needsReview)
  })

  it('names an extension by its id and an unsigned one by an unknown author', () => {
    expect(row({ author: '' })).toMatchObject({ name: 'git', identity: '1.0.0 · unknown author' })
  })

  it('says an update waits when a version is staged', () => {
    expect(row({ stagedVersion: '2.0.0' }).updateWaiting).toBe(true)
    expect(row().updateWaiting).toBe(false)
  })

  it('lists what a review shows, naming the tools agents get and the host', () => {
    const shown = row({}, [grantOf('git', 'mcp'), grantOf('git', 'process:git')])
    expect(shown.adds).toEqual(['A Review tab'])
    expect(shown.asks.map((ask) => ask.label)).toEqual(['give agents its tools: run', 'run git'])
    expect(shown.asks[1].sentence).toContain('on build-box')
  })

  it('shows a refusal in the state line when it is off, and beside it when it is on', () => {
    const failures = { git: 'refused' }
    expect(row({}, [], failures)).toMatchObject({ state: { text: 'Off: refused' } })
    expect(row({}, [], failures).failure).toBeUndefined()
    expect(row({ state: 'running' }, [], failures)).toMatchObject({
      state: { text: 'On' },
      failure: 'refused',
    })
  })

  it('leaves out an extension that is being uninstalled', () => {
    expect(rows({ desired: 'uninstalling' })).toEqual([])
  })
})
