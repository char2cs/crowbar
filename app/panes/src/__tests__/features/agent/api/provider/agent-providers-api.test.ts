import { threadRecord } from '@/__tests__/__fixtures__/entities/space-entities'
import {
  projectDTO,
  putEntities,
  resetEntities,
} from '@/__tests__/__fixtures__/entities/sidebar-entities'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

const apiFetch = vi.fn()
vi.mock('@/lib/api/fetch', () => ({ apiFetch: (...a: unknown[]) => apiFetch(...a) }))

import * as api from '@/features/agent/api/provider/agent-providers-api'
import type { AgentProvider } from '@/features/agent/api/provider/agent-provider'
import { useSettingsStore } from '@/features/settings/stores/settings-store'

const BARE = { displayName: 'Claude', icon: '<svg/>' }
const CATALOGUE_PROVIDER = {
  id: 'codex',
  displayName: 'Codex',
  icon: '<svg/>',
  connected: true,
  enabled: true,
  mcpEnabled: true,
  modelSelect: true,
  effortSelect: true,
  models: ['gpt-5.6-sol', 'gpt-5.6-luna'],
  efforts: {
    '': ['low', 'medium', 'high'],
    'gpt-5.6-sol': ['low', 'medium', 'high', 'max', 'ultra'],
    'gpt-5.6-luna': ['low', 'medium', 'high', 'max'],
  },
}
const PREFERENCES = [
  { id: 'codex', disabled: false, mcpDisabled: true },
  { id: 'claude', disabled: true, mcpDisabled: false },
]

beforeEach(() => {
  resetEntities()
  putEntities('space', [projectDTO({ id: 'p1' })])
  putEntities('thread', [threadRecord({ thread: 'w1', spaceId: 'p1' })])
})

describe('agent-providers-api', () => {
  beforeEach(() => apiFetch.mockReset())

  it('listProviders asks the thread’s host for /v1/providers', async () => {
    apiFetch.mockResolvedValue([])
    await api.listProviders('w1')
    expect(apiFetch).toHaveBeenCalledWith('/v1/providers', undefined, undefined, 'local')
  })

  it('listProviders returns [] when the backend responds with no body', async () => {
    apiFetch.mockResolvedValue(undefined)
    const p = await api.listProviders('w1')
    expect(p).toEqual([])
  })

  it('listProviders maps connected + enabled + mcpEnabled', async () => {
    const sent = { id: 'codex', ...BARE, connected: true, enabled: true, mcpEnabled: false }
    apiFetch.mockResolvedValueOnce([sent])
    const out = await api.listProviders('w1')
    expect(out[0]).toMatchObject({ id: 'codex', connected: true, enabled: true, mcpEnabled: false })
  })

  it.each([
    ['compaction:true', { compaction: true }],
    ['compaction:false', { compaction: false }],
    ['hasTerminal:false and hotswap:true', { hasTerminal: false, hotswap: true }],
    ['terminalStartHere:true', { hasTerminal: true, terminalStartHere: true }],
  ])('listProviders carries %s through unchanged', async (_name, fields) => {
    apiFetch.mockResolvedValueOnce([{ id: 'claude', ...BARE, ...fields }])
    const out = await api.listProviders('w1')
    expect(out[0]).toMatchObject(fields)
  })

  it('listProviders carries the model/effort catalogue through unchanged', async () => {
    apiFetch.mockResolvedValueOnce([CATALOGUE_PROVIDER])
    const out = await api.listProviders('w1')
    expect(out[0].modelSelect).toBe(true)
    expect(out[0].effortSelect).toBe(true)
    expect(out[0].models).toEqual(['gpt-5.6-sol', 'gpt-5.6-luna'])
    expect(out[0].efforts?.['']).toEqual(['low', 'medium', 'high'])
    expect(out[0].efforts?.['gpt-5.6-luna']).toEqual(['low', 'medium', 'high', 'max'])
  })

  it('listProviders grounds omitted catalogues to empty', async () => {
    apiFetch.mockResolvedValueOnce([{ id: 'claude', ...BARE }])
    const out = await api.listProviders('w1')
    expect(out[0].models).toEqual([])
    expect(out[0].permissionLevels).toEqual([])
    expect(out[0].efforts).toEqual({})
  })

  it('updateProviderPreferences PUTs the ordered list and returns the resolved providers', async () => {
    apiFetch.mockResolvedValueOnce([
      { id: 'codex', displayName: 'Codex', icon: '', connected: true, enabled: true },
      { id: 'claude', displayName: 'Claude', icon: '', connected: true, enabled: false },
    ])
    const out = await api.updateProviderPreferences(PREFERENCES)
    const body = JSON.stringify({ providers: PREFERENCES })
    expect(apiFetch).toHaveBeenCalledWith(
      '/v1/providers',
      expect.objectContaining({ method: 'PUT', body }),
      undefined,
      undefined,
    )
    expect(out.map((p) => p.id)).toEqual(['codex', 'claude'])
    expect(out[1].enabled).toBe(false)
  })

  it('listGlobalProviders reads the local daemon’s list, or the named host’s own', async () => {
    apiFetch.mockResolvedValue([{ id: 'claude', displayName: 'Claude', icon: '<svg/>' }])

    await api.listGlobalProviders()
    await api.listGlobalProviders('host-1')

    expect(apiFetch.mock.calls[0]).toEqual(['/v1/providers', undefined, undefined, undefined])
    expect(apiFetch.mock.calls[1]).toEqual(['/v1/providers', undefined, undefined, 'host-1'])
  })

  it('updateProviderPreferences returns [] when the backend responds with no body', async () => {
    apiFetch.mockResolvedValueOnce(undefined)
    const out = await api.updateProviderPreferences([
      { id: 'codex', disabled: false, mcpDisabled: false },
    ])
    expect(out).toEqual([])
  })

  it('uploads descriptor bytes without a Blob-backed request body', async () => {
    apiFetch.mockResolvedValueOnce({ id: 'claude-custom', findings: [] })
    const file = new File(['id: claude-custom\n'], 'claude-custom.yaml', {
      type: 'application/yaml',
    })

    const report = await api.uploadDescriptor(file)

    expect(report.id).toBe('claude-custom')
    expect(apiFetch).toHaveBeenCalledWith(
      '/v1/providers/descriptors',
      expect.objectContaining({
        method: 'POST',
        headers: { 'Content-Type': 'application/yaml' },
        body: expect.any(Uint8Array),
      }),
    )
    const body = apiFetch.mock.calls[0][1].body as Uint8Array
    expect(new TextDecoder().decode(body)).toBe('id: claude-custom\n')
  })
})

describe('descriptor removal and reports', () => {
  beforeEach(() => apiFetch.mockReset())

  it('deletes the descriptor on the host asked for, with the id escaped', async () => {
    await api.removeDescriptor('my agent', 'host-1')

    expect(apiFetch).toHaveBeenCalledWith(
      '/v1/providers/descriptors/my%20agent',
      { method: 'DELETE' },
      undefined,
      'host-1',
    )
  })

  it('reads the reports of the host asked for', async () => {
    apiFetch.mockResolvedValue([{ id: 'mine', custom: true }])

    const reports = await api.getDescriptorReports('host-1')

    expect(reports).toEqual([{ id: 'mine', custom: true, findings: [] }])
    expect(apiFetch).toHaveBeenCalledWith(
      '/v1/providers/descriptors',
      undefined,
      undefined,
      'host-1',
    )
  })
})

describe('createSurfaceFor', () => {
  const CAN_START = {
    id: 'codex',
    hasTerminal: true,
    terminalStartHere: true,
  } as AgentProvider
  const CANNOT_START = {
    id: 'legacy',
    hasTerminal: true,
    terminalStartHere: false,
  } as AgentProvider

  function setLandingDefault(landing: 'chat' | 'terminal'): void {
    useSettingsStore.setState((state) => ({
      settings: { ...state.settings, chatIsDefaultPresentation: landing === 'chat' },
    }))
  }

  afterEach(() => setLandingDefault('chat'))

  it("names the terminal when that is the user's default and the provider may start there", () => {
    setLandingDefault('terminal')
    expect(api.createSurfaceFor(CAN_START)).toBe('terminal')
  })

  it('names nothing for a provider whose terminal is not a landing surface', () => {
    setLandingDefault('terminal')
    expect(api.createSurfaceFor(CANNOT_START)).toBeUndefined()
  })

  it("names nothing when the user's default is Chat, whichever provider it is", () => {
    setLandingDefault('chat')
    expect(api.createSurfaceFor(CAN_START)).toBeUndefined()
    expect(api.createSurfaceFor(CANNOT_START)).toBeUndefined()
  })

  it('lets an explicit surface win over the default, both ways round', () => {
    setLandingDefault('chat')
    expect(api.createSurfaceFor(CAN_START, 'terminal')).toBe('terminal')
    setLandingDefault('terminal')
    expect(api.createSurfaceFor(CAN_START, 'chat')).toBe('chat')
  })

  it('never names the terminal for an unresolved provider, though the gate is permissive', () => {
    setLandingDefault('terminal')
    expect(api.providerCanStartOnTerminal(undefined)).toBe(true)
    expect(api.createSurfaceFor(undefined)).toBeUndefined()
  })
})
