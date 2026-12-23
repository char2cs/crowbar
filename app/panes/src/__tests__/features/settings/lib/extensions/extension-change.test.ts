import { beforeEach, describe, expect, it, vi } from 'vitest'
import { applyChange, sendChange } from '@/features/settings/lib/extensions/extension-change'
import type { ExtensionChange } from '@/features/settings/lib/extensions/extension-change'
import { extensionRecord, grantOf } from '@/__tests__/__fixtures__/daemon/extension-daemon'

const api = vi.hoisted(() => ({ fetch: vi.fn() }))
vi.mock('@/lib/api/fetch', () => ({ apiFetch: api.fetch }))

beforeEach(() => api.fetch.mockReset())

const read = () => ({
  records: [extensionRecord('git'), extensionRecord('dw', { desired: 'enabled' })],
  grants: [
    { ...grantOf('git', 'mcp', 'approved'), basis: 'install', decidedAt: '2026-12-01T12:00:00Z' },
    grantOf('dw', 'mcp'),
  ],
  names: {},
  declared: {},
  values: [{ key: 'git.x', value: 'true' }],
})

describe('applyChange', () => {
  it.each([
    ['turns on', { id: 'git', enabled: true }, ['enabled', 'enabled'], ['approved']],
    ['turns off', { id: 'dw', enabled: false }, ['disabled', 'disabled'], ['approved']],
    [
      'revokes',
      { id: 'git', capability: 'mcp', approved: false },
      ['disabled', 'enabled'],
      ['needs-approval'],
    ],
    [
      'approves',
      { id: 'dw', capability: 'mcp', approved: true },
      ['disabled', 'enabled'],
      ['approved', 'approved'],
    ],
  ])('%s only what it names', (_label, change, desired, grants) => {
    const next = applyChange(read(), change as ExtensionChange)
    expect(next.records.map((r) => r.desired)).toEqual(desired)
    expect(next.grants.map((g) => g.state).slice(0, grants.length)).toEqual(grants)
  })

  it('takes a waiting update off the one it names', () => {
    const staged = { version: '2.0.0' }
    const held = read()
    const records = [extensionRecord('git', { staged, stagedVersion: '2.0.0' })]

    const next = applyChange({ ...held, records }, { id: 'git', accept: true })

    expect(next.records[0]).toMatchObject({ staged: undefined, stagedVersion: undefined })
  })

  it.each([
    ['writes a value', false, [{ key: 'git.x', value: 'false' }]],
    ['writes text as the daemon keeps it', 'dev', [{ key: 'git.x', value: 'dev' }]],
    ['resets to the default', undefined, []],
  ])('%s', (_, value, values) => {
    expect(applyChange(read(), { id: 'git', key: 'git.x', value }).values).toEqual(values)
  })

  it('drops when and why a grant was approved once it is revoked', () => {
    const next = applyChange(read(), { id: 'git', capability: 'mcp', approved: false })
    expect(next.grants[0]).toEqual(grantOf('git', 'mcp'))
  })
})

describe('sendChange', () => {
  it.each([
    [{ id: 'git', accept: true }, '/v1/extensions/git/accept', { method: 'POST' }],
    [
      { id: 'git', key: 'git.x', value: false },
      '/v1/settings/git.x',
      { method: 'PUT', body: '{"value":false}' },
    ],
    [
      { id: 'git', key: 'git.x', space: 's1', value: 2 },
      '/v1/settings/git.x',
      { method: 'PUT', body: '{"value":2,"space":"s1"}' },
    ],
    [{ id: 'git', key: 'git.x' }, '/v1/settings/git.x', { method: 'DELETE' }],
    [{ id: 'git', key: 'git.x', space: 's1' }, '/v1/settings/git.x?space=s1', { method: 'DELETE' }],
    [{ id: 'git', enabled: true }, '/v1/extensions/git/enable', { method: 'POST' }],
    [{ id: 'git', enabled: false }, '/v1/extensions/git/disable', { method: 'POST' }],
    [
      { id: 'git', capability: 'agents:start', approved: true },
      '/v1/permissions',
      { method: 'POST', body: '{"extension":"git","grant":"agents:start"}' },
    ],
    [
      { id: 'git', capability: 'use:crowbar:forge/hosting@1.0.0', approved: false },
      '/v1/permissions/git:use%3Acrowbar%3Aforge%2Fhosting%401.0.0',
      { method: 'DELETE' },
    ],
  ])('sends %o to %s on the host', async (change, path, init) => {
    await sendChange('h1', change as ExtensionChange)
    expect(api.fetch).toHaveBeenCalledWith(path, init, undefined, 'h1')
  })
})
