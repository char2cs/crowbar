import { act, fireEvent, render, screen } from '@testing-library/react'
import { vi } from 'vitest'
import { ExtensionsSettings } from '@/features/settings/components/extensions/extensions-settings'
import type { ExtensionIntent } from '@/features/window/native-chrome/screen/settings/extension-intent'
import type { NativeExtensionsSettings } from '@/features/window/native-chrome/screen/settings/native-extensions-settings'

type Extension = NativeExtensionsSettings['extensions'][number]

export const extensionRow = (patch: Partial<Extension> = {}): Extension => ({
  id: 'git',
  name: 'Git',
  identity: '1.0.0 · Ada',
  state: { tone: 'plain', text: 'Off' },
  enabled: false,
  needsReview: false,
  updateWaiting: false,
  permissions: [
    { capability: 'process:git', label: 'Run git', status: 'Needs approval', approved: false },
    { capability: 'mcp', label: 'Give agents its tools', status: 'Approved', approved: true },
  ],
  adds: ['A Review tab'],
  asks: [{ label: 'run git', sentence: 'Git wants to run git.' }],
  tools: [{ name: 'status', description: 'Shows status' }],
  settings: [],
  ...patch,
})

export const onRow = (patch: Partial<Extension> = {}) => extensionRow({ enabled: true, ...patch })

export const waitingUpdate = {
  version: '2.0.0',
  adds: ['A Prune command'],
  asks: [{ label: 'run rm', sentence: 'Git wants to run rm.' }],
  tools: [],
  commands: ['rm -rf build'],
}

export function showExtensions(...extensions: Extension[]) {
  const send = vi.fn<(intent: ExtensionIntent) => void>()
  const at = (held: Extension[]) => (
    <ExtensionsSettings
      snapshot={{ hostId: 'h1', hostName: 'dockerlab', status: 'ready', extensions: held }}
      send={send}
    />
  )
  const view = render(at(extensions))
  const replace = (...next: Extension[]) => act(() => view.rerender(at(next)))
  return { send, replace }
}

export const press = (name: string) => fireEvent.click(screen.getByRole('button', { name }))
