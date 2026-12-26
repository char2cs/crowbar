import { act, fireEvent, render, screen } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { MobileExtensionsSettings } from '@/features/settings/components/mobile/mobile-extensions-settings'
import { extensionRow } from '@/__tests__/__fixtures__/settings/shown-extensions'

const bridge = vi.hoisted(() => ({
  post: vi.fn(),
  deliver: null as null | ((snapshot: unknown) => void),
}))
vi.mock('@/lib/shell/shell-page-bridge', () => ({
  postToShell: bridge.post,
  receiveShellSnapshots: (_channel: string, callback: (snapshot: unknown) => void) => {
    bridge.deliver = callback
    return () => {}
  },
}))

function show(...extensions: unknown[]) {
  render(<MobileExtensionsSettings />)
  act(() => bridge.deliver?.({ hostId: 'h1', hostName: 'dockerlab', status: 'ready', extensions }))
}

beforeEach(() => {
  bridge.post.mockReset()
  bridge.deliver = null
})

describe('MobileExtensionsSettings', () => {
  it('waits for the shell, then says when nothing is installed', () => {
    render(<MobileExtensionsSettings />)
    expect(screen.getByText('Loading extensions…')).toBeInTheDocument()

    act(() => bridge.deliver?.({ hostId: 'h1', status: 'ready', extensions: [] }))

    expect(screen.getByText('No extensions yet')).toBeInTheDocument()
  })

  it('draws what the shell sends and posts what is done with it back', () => {
    show(extensionRow())

    fireEvent.click(screen.getByRole('switch', { name: 'Turn Git on' }))

    expect(bridge.post).toHaveBeenCalledWith('extensions', {
      type: 'setExtensionEnabled',
      id: 'git',
      enabled: true,
    })
  })
})
