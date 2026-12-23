import { act, fireEvent, render, screen } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { MobileExtensionsSettings } from '@/features/settings/components/mobile/mobile-extensions-settings'
import type { NativeExtensionsSettings } from '@/features/window/native-chrome/screen/settings/native-extensions-settings'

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

type Extension = NativeExtensionsSettings['extensions'][number]

const extension = (patch: Partial<Extension> = {}): Extension => ({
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
  ...patch,
})

function show(...extensions: Extension[]) {
  render(<MobileExtensionsSettings />)
  act(() => bridge.deliver?.({ hostId: 'h1', hostName: 'dockerlab', status: 'ready', extensions }))
}

const click = (name: string) => fireEvent.click(screen.getByRole('button', { name }))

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

  it('lists name, identity, state and a waiting update', () => {
    show(extension({ updateWaiting: true, failure: 'no disk' }))

    for (const text of ['Git', '1.0.0 · Ada', 'Off', 'Update waiting for review']) {
      expect(screen.getByText(text)).toBeInTheDocument()
    }
    expect(screen.getByRole('alert')).toHaveTextContent('no disk')
  })

  it('posts the switch', () => {
    show(extension())

    fireEvent.click(screen.getByRole('switch', { name: 'Turn Git on' }))

    expect(bridge.post).toHaveBeenCalledWith('extensions', {
      type: 'setExtensionEnabled',
      id: 'git',
      enabled: true,
    })
  })

  it.each([
    ['Approve Run git', 'approveGrant', 'process:git'],
    ['Revoke Give agents its tools', 'revokeGrant', 'mcp'],
  ])('posts %s from the permissions', (button, type, capability) => {
    show(extension())
    click('Git details')

    click(button)

    expect(bridge.post).toHaveBeenCalledWith('extensions', { type, extension: 'git', capability })
  })

  it.each([
    { where: 'the list', needsReview: false },
    { where: 'the list, unreviewed', needsReview: true },
  ])('opens the details, changing nothing, on a tap on row text in $where', ({ needsReview }) => {
    show(extension({ needsReview }))

    fireEvent.click(screen.getByText('1.0.0 · Ada'))

    expect(screen.getByText('Run git')).toBeInTheDocument()
    expect(bridge.post).not.toHaveBeenCalled()
  })

  it.each([['Run git'], ['Needs approval'], ['Approved']])(
    'decides no permission on a tap on the text %s',
    (text) => {
      show(extension())
      click('Git details')

      fireEvent.click(screen.getByText(text))

      expect(bridge.post).not.toHaveBeenCalled()
    },
  )

  it('offers Review instead of a switch, and Turn on enables', () => {
    show(extension({ needsReview: true }))
    expect(screen.queryByRole('switch')).not.toBeInTheDocument()

    click('Review Git')

    for (const text of [
      'On dockerlab',
      'A Review tab',
      'run git: Git wants to run git.',
      'status: Shows status',
    ]) {
      expect(screen.getByText(text)).toBeInTheDocument()
    }
    click('Turn on')
    expect(bridge.post).toHaveBeenCalledWith('extensions', {
      type: 'setExtensionEnabled',
      id: 'git',
      enabled: true,
    })
    expect(screen.queryByRole('group', { name: 'Review' })).not.toBeInTheDocument()
  })

  it('leaves the extension alone on Not now', () => {
    show(extension({ needsReview: true }))
    click('Git details')
    click('Review')

    click('Not now')

    expect(bridge.post).not.toHaveBeenCalled()
    expect(screen.getByRole('button', { name: 'Review Git' })).toBeInTheDocument()
  })
})
