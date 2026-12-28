import { describe, expect, it } from 'vitest'
import { extensionRows } from '@/features/settings/lib/extensions/extension-rows'
import { extensionRecord, grantOf } from '@/__tests__/__fixtures__/daemon/extension-daemon'

const rows = (
  patch: Record<string, unknown> = {},
  grants = [grantOf('git', 'process:git')],
  failures: Record<string, string> = {},
) =>
  extensionRows(
    { records: [extensionRecord('git', patch)], grants, values: [] },
    { failures, host: 'build-box' },
  )
const row = (...args: Parameters<typeof rows>) => rows(...args)[0]

describe('extensionRows', () => {
  it.each([
    [{ state: 'crashed', reason: 'boom' }, 'error', 'Crashed: boom'],
    [{ state: 'queue-failed', reason: 'no disk' }, 'error', 'queue-failed: no disk'],
    [{ state: 'needs-newer-crowbar' }, 'warning', 'Needs a newer Crowbar'],
    [
      { state: 'idle', stopped: [{ name: 'fs.changed in /one', reason: 'trapped' }] },
      'warning',
      'Switched off after crashing 3 times: fs.changed in /one (trapped)',
    ],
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

  it('names an extension that is off by its manifest name', () => {
    expect(row({ name: 'Git', desired: 'disabled' }).name).toBe('Git')
  })

  it('says an update waits when a version is staged', () => {
    expect(row({ stagedVersion: '2.0.0' }).updateWaiting).toBe(true)
    expect(row().updateWaiting).toBe(false)
  })

  it('lists what a waiting update asks for', () => {
    const staged = {
      version: '2.0.0',
      adds: [{ kind: 'command', title: 'Prune' }],
      grants: ['process:rm'],
      templates: ['rm -rf build'],
    }

    expect(row({ staged, stagedVersion: '2.0.0' }).update).toEqual({
      version: '2.0.0',
      adds: ['A Prune command'],
      asks: [{ label: 'run rm', sentence: expect.stringContaining('on build-box') }],
      tools: [],
      commands: ['rm -rf build'],
    })
    expect(row().update).toBeUndefined()
  })

  it('carries the settings of an extension that is off with their stored values', () => {
    const declared = { key: 'git.x', section: 'S', title: 'T', description: '', scope: 'global' }
    const settings = [{ ...declared, type: 'boolean', default: false }]
    const [shown] = extensionRows(
      {
        records: [extensionRecord('git', { settings })],
        grants: [],
        values: [{ key: 'git.x', value: 'true' }],
      },
      { failures: {} },
    )

    expect(shown.settings).toEqual([expect.objectContaining({ key: 'git.x', value: true })])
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
