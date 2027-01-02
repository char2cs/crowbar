import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react'
import { setDevice } from '@/__tests__/__fixtures__/shell/set-device'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { ComposerPlusButton } from '@/features/agent/composer/attach/picker/composer-plus-button'
import { useSlotFeed } from '@/features/agent/composer/slot/slot-feed'
import type { SlotComposerAction } from '@/sdk/slot/slot-composer-action'
import { enterSheetShell, leaveSheetShell } from '@/__tests__/__fixtures__/shell/sheet-shell'

afterEach(() => {
  leaveSheetShell()
  cleanup()
  setDevice('computer')
  useSlotFeed.setState({ actions: [], run: () => undefined })
})

function draw(overrides: Partial<Parameters<typeof ComposerPlusButton>[0]> = {}) {
  const props = {
    onOpenAttachFile: vi.fn(),
    onFiles: vi.fn(),
    onMentionFile: vi.fn(),
    onMentionThread: vi.fn(),
    onStartCommand: vi.fn(),
    ...overrides,
  }
  return { ...render(<ComposerPlusButton {...props} />), props }
}

const names = (items: HTMLElement[]) =>
  items.map((el) => el.querySelector('span')?.textContent ?? '')

describe('ComposerPlusButton for a mouse', () => {
  it('opens the board menu: attach, paste, then mention and command', async () => {
    const user = userEvent.setup()
    draw()
    await user.click(screen.getByRole('button', { name: /add to this message/i }))
    expect(names(await screen.findAllByRole('menuitem'))).toEqual([
      'Attach files…',
      'Paste image',
      'Mention a file',
      'Run a command',
      'Another thread',
    ])
  })

  it.each([
    ['attach files', 'onOpenAttachFile', undefined],
    ['mention a file', 'onMentionFile', undefined],
    ['another thread', 'onMentionThread', undefined],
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
      'Another thread',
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
})

describe('ComposerPlusButton for fingers', () => {
  const openMenu = async () => {
    setDevice('phone')
    const view = draw()
    await userEvent.setup().click(screen.getByRole('button', { name: /add to this message/i }))
    return view
  }

  it('offers the photo library and the camera before the pickers', async () => {
    await openMenu()
    expect(names(await screen.findAllByRole('menuitem'))).toEqual([
      'Photo library',
      'Take a photo',
      'Attach files',
      'Mention a file',
      'Run a command',
      'Another thread',
    ])
  })

  it('uploads what the photo library returns like a paste', async () => {
    const { props } = await openMenu()
    const input = screen.getByLabelText('Photo library', { selector: 'input' })
    const click = vi.spyOn(input, 'click')
    await userEvent.setup().click(await screen.findByRole('menuitem', { name: 'Photo library' }))
    expect(click).toHaveBeenCalledTimes(1)
    const photo = new File(['x'], 'IMG_1.jpg', { type: 'image/jpeg' })
    fireEvent.change(input, { target: { files: [photo] } })
    expect(props.onFiles).toHaveBeenCalledWith([photo])
  })
})

describe('ComposerPlusButton where the shell draws the add sheet', () => {
  it('opens that sheet and no menu of its own', async () => {
    enterSheetShell('add')
    const user = userEvent.setup()
    const { props } = draw()

    await user.click(screen.getByRole('button', { name: /add to this message/i }))

    expect(props.onOpenAttachFile).toHaveBeenCalledOnce()
    expect(screen.queryByRole('menu')).toBeNull()
  })
})
