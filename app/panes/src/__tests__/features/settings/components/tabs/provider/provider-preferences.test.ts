import { describe, expect, it } from 'vitest'
import {
  applyProviderPreferences,
  buildProviderPreferences,
  providerDisabledMap,
  reorderProviderIds,
<<<<<<< HEAD:app/panes/src/__tests__/features/settings/components/tabs/provider/provider-preferences.test.ts
} from '@/features/settings/components/tabs/provider/provider-preferences'
import type { AgentProvider } from '@/features/agent/api/provider/agent-provider'
=======
} from '@/features/settings/components/tabs/provider/provider-preferences'
import type { AgentProvider } from '@/features/agent/api/provider/agent-provider'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/__tests__/features/settings/components/tabs/provider-preferences.test.ts

interface ProviderSwitches {
  enabled: boolean
  mcpEnabled?: boolean
}

const provider = (id: string, { enabled, mcpEnabled = true }: ProviderSwitches): AgentProvider => ({
  id,
  displayName: id,
  icon: '',
  connected: true,
  enabled,
  mcpEnabled,
  modelSelect: false,
  effortSelect: false,
  compaction: false,
  hasTerminal: true,
  hotswap: false,
  terminalStartHere: false,
})

describe('provider-preferences', () => {
  it('providerDisabledMap inverts both switches per id', () => {
    const map = providerDisabledMap([
      provider('codex', { enabled: true, mcpEnabled: false }),
      provider('claude', { enabled: false, mcpEnabled: true }),
    ])
    expect(map).toEqual({
      codex: { disabled: false, mcpDisabled: true },
      claude: { disabled: true, mcpDisabled: false },
    })
  })

  it('buildProviderPreferences maps ordered ids + flags to the wire payload', () => {
    expect(
      buildProviderPreferences(['codex', 'claude'], {
        claude: { disabled: true, mcpDisabled: true },
      }),
    ).toEqual([
      { id: 'codex', disabled: false, mcpDisabled: false },
      { id: 'claude', disabled: true, mcpDisabled: true },
    ])
  })

  it.each([
    ['moves the dragged id into the target slot', 'codex', 'claude', ['codex', 'claude']],
    ['is a no-op when the drag did not move', 'codex', 'codex', ['claude', 'codex']],
    ['is a no-op when an id is unknown', 'ghost', 'claude', ['claude', 'codex']],
  ])('reorderProviderIds %s', (_name, active, over, expected) => {
    expect(reorderProviderIds(['claude', 'codex'], active, over)).toEqual(expected)
  })

  it('reorder → payload: a drag produces the full ordered preference set', () => {
    const providers = [provider('claude', { enabled: true }), provider('codex', { enabled: false })]
    const reordered = reorderProviderIds(
      providers.map((p) => p.id),
      'codex',
      'claude',
    )
    expect(buildProviderPreferences(reordered, providerDisabledMap(providers))).toEqual([
      { id: 'codex', disabled: true, mcpDisabled: false },
      { id: 'claude', disabled: false, mcpDisabled: false },
    ])
  })

  it('a reorder preserves mcpDisabled on every row', () => {
    const providers = [
      provider('claude', { enabled: true, mcpEnabled: false }),
      provider('codex', { enabled: true, mcpEnabled: true }),
    ]
    const reordered = reorderProviderIds(
      providers.map((p) => p.id),
      'codex',
      'claude',
    )
    expect(buildProviderPreferences(reordered, providerDisabledMap(providers))).toEqual([
      { id: 'codex', disabled: false, mcpDisabled: false },
      { id: 'claude', disabled: false, mcpDisabled: true },
    ])
  })

  it('an enable toggle preserves mcpDisabled on the row it flips', () => {
    const providers = [provider('claude', { enabled: true, mcpEnabled: false })]
    const flags = providerDisabledMap(providers)
    const next = { ...flags, claude: { disabled: true, mcpDisabled: flags.claude.mcpDisabled } }
    expect(buildProviderPreferences(['claude'], next)).toEqual([
      { id: 'claude', disabled: true, mcpDisabled: true },
    ])
  })

  describe('applyProviderPreferences', () => {
    it('reorders the list and rewrites both switches from the flags map', () => {
      const providers = [
        provider('claude', { enabled: true }),
        provider('codex', { enabled: true }),
      ]
      expect(
        applyProviderPreferences(providers, ['codex', 'claude'], {
          claude: { disabled: true, mcpDisabled: true },
        }),
      ).toEqual([
        provider('codex', { enabled: true, mcpEnabled: true }),
        provider('claude', { enabled: false, mcpEnabled: false }),
      ])
    })

    it('keeps every other field of the provider row untouched', () => {
      const providers = [
        { ...provider('codex', { enabled: true }), displayName: 'Codex', connected: false },
      ]
      expect(applyProviderPreferences(providers, ['codex'], {})[0]).toMatchObject({
        displayName: 'Codex',
        connected: false,
        enabled: true,
        mcpEnabled: true,
      })
    })

    it('ignores ids the list does not have', () => {
      const providers = [provider('codex', { enabled: true })]
      expect(applyProviderPreferences(providers, ['ghost', 'codex'], {})).toEqual([
        provider('codex', { enabled: true }),
      ])
    })
  })

  it('toggle → payload: flipping one id keeps order and the other flags', () => {
    const providers = [provider('codex', { enabled: true }), provider('claude', { enabled: true })]
    const flags = providerDisabledMap(providers)
    const disabled = { ...flags, codex: { disabled: true, mcpDisabled: false } }
    expect(
      buildProviderPreferences(
        providers.map((p) => p.id),
        disabled,
      ),
    ).toEqual([
      { id: 'codex', disabled: true, mcpDisabled: false },
      { id: 'claude', disabled: false, mcpDisabled: false },
    ])
  })
})
