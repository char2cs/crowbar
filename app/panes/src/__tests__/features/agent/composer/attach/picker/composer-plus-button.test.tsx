import { act, cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { ComposerPlusButton } from '@/features/agent/composer/attach/picker/composer-plus-button'
import { useSlotFeed } from '@/features/agent/composer/slot/slot-feed'
import type { SlotComposerAction } from '@/sdk/slot/slot-composer-action'

const platform = vi.hoisted(() => ({ mobile: false }))
vi.mock('@/lib/shell/platform', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@/lib/shell/platform')>()),
  get IS_MOBILE() {
    return platform.mobile
  },
}))

const chrome = vi.hoisted(() => ({
  native: false,
  show: vi.fn(),
  listener: null as null | ((intent: { type: string; id?: string }) => void),
}))
function listenToChrome(cb: typeof chrome.listener) {
  chrome.listener = cb
  return () => {
    chrome.listener = null
  }
}

vi.mock('@/features/window/native-chrome/native-chrome-bridge', () => ({
  hasNativeChrome: () => chrome.native,
  setNativePlusMenu: chrome.show,
  onNativeChromeIntent: listenToChrome,
}))

afterEach(() => {
  cleanup()
  platform.mobile = false
  chrome.native = false
  chrome.show.mockClear()
  useSlotFeed.setState({ actions: [], run: () => undefined })
})

function draw(overrides: Partial<Parameters<typeof ComposerPlusButton>[0]> = {}) {
  const props = {
    onOpenAttachFile: vi.fn(),
    onFiles: vi.fn(),
    onMentionFile: vi.fn(),
    onStartCommand: vi.fn(),
    ...overrides,
  }
  return { ...render(<ComposerPlusButton {...props} />), props }
}

const NATIVE_ROWS = [
  { id: 'photos', title: 'Photo library', icon: 'Images', hint: null, divider: false },
  { id: 'camera', title: 'Take a photo', icon: 'Camera', hint: null, divider: false },
  { id: 'attach', title: 'Attach files', icon: 'Paperclip', hint: null, divider: false },
  { id: 'mention', title: 'Mention a file', icon: 'At', hint: '@', divider: true },
  { id: 'command', title: 'Run a command', icon: 'TerminalWindow', hint: '/', divider: false },
]

const names = (items: HTMLElement[]) =>
  items.map((el) => el.querySelector('span')?.textContent ?? '')

describe('ComposerPlusButton on a desktop', () => {
  it('opens the board menu: attach, paste, then mention and command', async () => {
    const user = userEvent.setup()
    draw()
    await user.click(screen.getByRole('button', { name: /add to this message/i }))
    expect(names(await screen.findAllByRole('menuitem'))).toEqual([
      'Attach files…',
      'Paste image',
      'Mention a file',
      'Run a command',
    ])
  })

  it.each([
    ['attach files', 'onOpenAttachFile', undefined],
    ['mention a file', 'onMentionFile', undefined],
    ['run a command', 'onStartCommand', undefined],
  ] as const)('routes "%s" to %s', async (row, action, arg) => {
    const user = userEvent.setup()
    const { props } = draw()
    await user.click(screen.getByRole('button', { name: /add to this message/i }))
    await user.click(await screen.findByRole('menuitem', { name: new RegExp(row, 'i') }))
    expect(props[action]).toHaveBeenCalledTimes(1)
    if (arg) expect(props[action]).toHaveBeenCalledWith(arg)
  })

  it('offers stashed prompts only when there are some, and restores them on click', async () => {
    const user = userEvent.setup()
    const { props, unmount } = draw({ onRestoreStash: vi.fn() })
    await user.click(screen.getByRole('button', { name: /add to this message/i }))
    await user.click(await screen.findByRole('menuitem', { name: /restore stash/i }))
    expect(props.onRestoreStash).toHaveBeenCalledTimes(1)
    unmount()

    draw()
    await user.click(screen.getByRole('button', { name: /add to this message/i }))
    await screen.findByRole('menuitem', { name: /run a command/i })
    expect(screen.queryByRole('menuitem', { name: /restore stash/i })).toBeNull()
  })

  it('hands the clipboard image to the composer as a file', async () => {
    const png = new Blob(['x'], { type: 'image/png' })
    const read = vi.fn(async () => [{ types: ['image/png'], getType: async () => png }])
    const user = userEvent.setup()
    Object.defineProperty(navigator, 'clipboard', { value: { read }, configurable: true })
    const { props } = draw()
    await user.click(screen.getByRole('button', { name: /add to this message/i }))
    await user.click(await screen.findByRole('menuitem', { name: /paste image/i }))
    await waitFor(() => expect(props.onFiles).toHaveBeenCalledTimes(1))
    const [files] = vi.mocked(props.onFiles).mock.calls[0]!
    expect(files.map((file: File) => file.name)).toEqual(['pasted-image.png'])
  })

  it('hands nothing over when the clipboard holds no image', async () => {
    const read = vi.fn(async () => [{ types: ['text/plain'], getType: async () => new Blob() }])
    const user = userEvent.setup()
    Object.defineProperty(navigator, 'clipboard', { value: { read }, configurable: true })
    const { props } = draw()
    await user.click(screen.getByRole('button', { name: /add to this message/i }))
    await user.click(await screen.findByRole('menuitem', { name: /paste image/i }))
    await waitFor(() => expect(read).toHaveBeenCalled())
    expect(props.onFiles).not.toHaveBeenCalled()
  })

  it('marks the trigger data-open only while the menu is open', async () => {
    const user = userEvent.setup()
    draw()
    const trigger = screen.getByRole('button', { name: /add to this message/i })
    expect(trigger).not.toHaveAttribute('data-open')
    await user.click(trigger)
    await screen.findByRole('menuitem', { name: /paste image/i })
    expect(trigger).toHaveAttribute('data-open')
  })
})

const SKETCH: SlotComposerAction = {
  extensionId: 'draw',
  id: 'draw.new',
  label: 'New sketch',
  icon: 'pencil',
  enabled: true,
  params: { mode: 'blank' },
}

describe('ComposerPlusButton with composer actions', () => {
  it('lists the core entries first and then each declared action', async () => {
    useSlotFeed.setState({ actions: [SKETCH, { ...SKETCH, id: 'draw.grid', label: 'Grid' }] })
    const user = userEvent.setup()
    draw()
    await user.click(screen.getByRole('button', { name: /add to this message/i }))
    expect(names(await screen.findAllByRole('menuitem'))).toEqual([
      'Attach files…',
      'Paste image',
      'Mention a file',
      'Run a command',
      'New sketch',
      'Grid',
    ])
  })

  it('runs the action with its params when it is clicked', async () => {
    const run = vi.fn()
    useSlotFeed.setState({ actions: [SKETCH], run })
    const user = userEvent.setup()
    draw()
    await user.click(screen.getByRole('button', { name: /add to this message/i }))
    await user.click(await screen.findByRole('menuitem', { name: /new sketch/i }))
    expect(run).toHaveBeenCalledWith(SKETCH)
  })

  it('shows a disabled action as disabled and runs nothing', async () => {
    const run = vi.fn()
    useSlotFeed.setState({ actions: [{ ...SKETCH, enabled: false }], run })
    const user = userEvent.setup()
    draw()
    await user.click(screen.getByRole('button', { name: /add to this message/i }))
    const item = await screen.findByRole('menuitem', { name: /new sketch/i })
    expect(item).toHaveAttribute('aria-disabled', 'true')
    await user.click(item)
    expect(run).not.toHaveBeenCalled()
  })

  it('offers only the enabled actions to the phone sheet, marking checked ones', async () => {
    platform.mobile = true
    chrome.native = true
    useSlotFeed.setState({
      actions: [
        { ...SKETCH, checked: true },
        { ...SKETCH, id: 'draw.off', label: 'Hidden', enabled: false },
      ],
    })
    draw()
    await userEvent.setup().click(screen.getByRole('button', { name: /add to this message/i }))
    const sent = chrome.show.mock.calls.at(-1)![0] as { items: { id: string; title: string }[] }
    expect(sent.items.slice(-1)).toEqual([
      expect.objectContaining({ id: 'draw/draw.new', title: '✓ New sketch', icon: 'PencilSimple' }),
    ])
  })
})

describe('ComposerPlusButton on the phone', () => {
  const openSheet = async (overrides: Parameters<typeof draw>[0] = {}) => {
    platform.mobile = true
    chrome.native = true
    const view = draw(overrides)
    await userEvent.setup().click(screen.getByRole('button', { name: /add to this message/i }))
    return view
  }

  it('hands the native sheet the board rows: photo library, camera, attach, then the pickers', async () => {
    await openSheet()
    expect(screen.queryByRole('menuitem')).toBeNull()
    expect(chrome.show).toHaveBeenLastCalledWith({
      open: true,
      title: 'Add to this message',
      items: NATIVE_ROWS,
    })
  })

  it.each([
    ['attach', 'onOpenAttachFile'],
    ['mention', 'onMentionFile'],
    ['command', 'onStartCommand'],
  ] as const)('routes the native row "%s" to %s and closes the sheet', async (id, action) => {
    const { props } = await openSheet()
    act(() => chrome.listener?.({ type: 'pickPlusItem', id }))
    expect(props[action]).toHaveBeenCalledTimes(1)
    expect(chrome.listener).toBeNull()
  })

  it('closes without running anything when the sheet is dismissed', async () => {
    const { props } = await openSheet()
    act(() => chrome.listener?.({ type: 'closePlusMenu' }))
    expect(chrome.listener).toBeNull()
    expect(props.onOpenAttachFile).not.toHaveBeenCalled()
  })

  it('uploads what the photo library returns like a paste', async () => {
    const { props } = await openSheet()
    const input = screen.getByLabelText('Photo library', { selector: 'input' })
    const click = vi.spyOn(input, 'click')
    act(() => chrome.listener?.({ type: 'pickPlusItem', id: 'photos' }))
    expect(click).toHaveBeenCalledTimes(1)
    const photo = new File(['x'], 'IMG_1.jpg', { type: 'image/jpeg' })
    fireEvent.change(input, { target: { files: [photo] } })
    expect(props.onFiles).toHaveBeenCalledWith([photo])
  })

  it('keeps the menu where the native chrome is absent', async () => {
    platform.mobile = true
    draw()
    await userEvent.setup().click(screen.getByRole('button', { name: /add to this message/i }))
    expect(names(await screen.findAllByRole('menuitem'))).toEqual([
      'Photo library',
      'Take a photo',
      'Attach files',
      'Mention a file',
      'Run a command',
    ])
  })
})
