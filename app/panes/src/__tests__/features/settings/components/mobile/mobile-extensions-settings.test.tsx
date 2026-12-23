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
  settings: [],
  ...patch,
})

const on = (patch: Partial<Extension> = {}) => extension({ enabled: true, ...patch })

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
    show(on())
    click('Git details')

    click(button)

    expect(bridge.post).toHaveBeenCalledWith('extensions', { type, extension: 'git', capability })
  })

  it('opens the details, changing nothing, on a tap on row text', () => {
    show(on())

    fireEvent.click(screen.getByText('1.0.0 · Ada'))

    expect(screen.getByText('Run git')).toBeInTheDocument()
    expect(bridge.post).not.toHaveBeenCalled()
  })

  it.each([
    ['an extension that is off', {}],
    ['one not yet reviewed', { needsReview: true }],
  ])('gives %s no page of its own and keeps its row', (_, patch) => {
    show(extension(patch))

    fireEvent.click(screen.getByText('1.0.0 · Ada'))

    expect(screen.queryByRole('button', { name: 'Git details' })).toBeNull()
    expect(screen.queryByText('Run git')).toBeNull()
    expect(screen.getByText('Git')).toBeInTheDocument()
  })

  it('leaves a page whose extension is turned off', () => {
    show(on())
    click('Git details')

    act(() => bridge.deliver?.({ hostId: 'h1', status: 'ready', extensions: [extension()] }))

    expect(screen.queryByText('Run git')).toBeNull()
    expect(screen.getByRole('switch', { name: 'Turn Git on' })).not.toBeChecked()
  })

  it.each([['Run git'], ['Needs approval'], ['Approved']])(
    'decides no permission on a tap on the text %s',
    (text) => {
      show(on())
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
    click('Review Git')

    click('Not now')

    expect(bridge.post).not.toHaveBeenCalled()
    expect(screen.getByRole('button', { name: 'Review Git' })).toBeInTheDocument()
  })

  const update = {
    version: '2.0.0',
    adds: ['A Prune command'],
    asks: [{ label: 'run rm', sentence: 'Git wants to run rm.' }],
    tools: [],
    commands: ['rm -rf build'],
  }

  it('reviews a waiting update beside the switch, and Update accepts it', () => {
    show(on({ updateWaiting: true, update }))
    expect(screen.getByRole('switch', { name: 'Turn Git on' })).toBeChecked()

    click('Review Git')

    for (const text of ['Update Git to 2.0.0?', '2.0.0 · Ada', 'A Prune command', 'rm -rf build']) {
      expect(screen.getByText(text)).toBeInTheDocument()
    }
    click('Update')
    expect(bridge.post).toHaveBeenCalledWith('extensions', { type: 'acceptUpdate', id: 'git' })
  })

  const setting = (patch: Partial<Extension['settings'][number]>) => ({
    key: 'git.x',
    section: 'Git View',
    title: 'Compact',
    description: 'Denser',
    type: 'boolean',
    value: false,
    changed: false,
    ...patch,
  })
  const wrote = (value: unknown) =>
    expect(bridge.post).toHaveBeenCalledWith('extensions', {
      type: 'setExtensionSetting',
      extension: 'git',
      key: 'git.x',
      value,
    })

  const openPage = (patch: Partial<Extension['settings'][number]>) => {
    show(on({ settings: [setting(patch)] }))
    click('Git details')
  }

  it('says an extension without settings has none', () => {
    show(on())
    click('Git details')

    expect(screen.getByText('No settings of its own')).toBeInTheDocument()
  })

  it('draws the extension’s own settings under their section, and writes a switch', () => {
    openPage({})
    expect(screen.getByText('Git View')).toBeInTheDocument()

    fireEvent.click(screen.getByRole('switch', { name: 'Compact' }))

    wrote(true)
  })

  it.each([
    ['string', 'main', 'trunk', 'trunk'],
    ['number', 4, '8', 8],
  ])('writes a %s once it is left or entered', (type, value, typed, written) => {
    openPage({ type, value })
    const field = screen.getByLabelText('Compact')
    fireEvent.change(field, { target: { value: typed } })
    expect(bridge.post).not.toHaveBeenCalled()

    fireEvent.keyDown(field, { key: 'Enter' })

    wrote(written)
  })

  it('writes nothing for a number field left empty or unchanged', () => {
    openPage({ type: 'number', value: 4 })
    const field = screen.getByLabelText('Compact')

    fireEvent.blur(field)
    fireEvent.change(field, { target: { value: '' } })
    fireEvent.blur(field)

    expect(bridge.post).not.toHaveBeenCalled()
  })

  it('resets a changed setting to its default', () => {
    openPage({ value: true, changed: true })

    click('Reset Compact')

    wrote(undefined)
  })
})
