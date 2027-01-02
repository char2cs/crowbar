import { act, createEvent, fireEvent, render, screen, waitFor } from '@testing-library/react'
import { dockRoomsDuring } from '@/__tests__/__fixtures__/shell/dock-frames'
import { enterSheetShell, leaveSheetShell } from '@/__tests__/__fixtures__/shell/sheet-shell'
import { setDevice } from '@/__tests__/__fixtures__/shell/set-device'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import * as promote from '@/components/layout/draft/draft-promote'
import { useDraftSendingStore } from '@/features/agent/lib/chat/draft-chat'
import * as drafts from '@/components/layout/draft/draft-thread'
import * as starts from '@/components/layout/draft/draft-start'
import * as uploads from '@/features/agent/api/upload/upload-chat-attachment'
import { deliverShellFileDrop } from '@/features/file-system/file-drop'
import { seedChatPaneRecord } from '@/__tests__/__fixtures__/panes/view-state'
import { observeResizes, rect } from '@/__tests__/__fixtures__/transcript/transcript-layout'
import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/panes/window-pane-store'
import { readDraft } from '@/features/agent/composer/draft/persist/draft-persistence'
import * as sender from '@/features/agent/stores/sending/prompt-sender'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { provider } from '@/__tests__/__fixtures__/chat/agent-chat'
import { forgetDraftFiles } from '@/features/agent/composer/draft/persist/draft-file'
import { formatChord } from '@/features/keymaps/lib/chord'
import { useFooterFeed } from '@/features/agent/composer/new-thread-footer/feed/footer-feed'
import {
  box,
  boxText,
  choose,
  grabbed,
  listed,
  notes,
  offerTrees,
  pane,
  pasteEvent,
  pipKeys,
  png,
  pressSend,
  start,
  type,
} from '@/__tests__/__fixtures__/composer/draft-chat-pane'

const agent = provider('agent-a', 'Agent A', {
  ...{ modelSelect: true, effortSelect: true, hotswap: false, terminalStartHere: true },
  ...{ models: ['m1'], efforts: { m1: ['low', 'high'] }, permissionLevels: ['guarded', 'trusted'] },
})

const catalog = vi.hoisted(() => ({ providers: [] as unknown[] }))

vi.mock('@/features/agent/hooks/pane/use-pane-providers', () => ({
  usePaneProviders: () => catalog.providers,
}))

function holdCreate() {
  const draft = {
    paneId: 'p1',
    draftId: 'draft-1',
    spaceId: 's1',
    folderId: '',
    parentThreadId: '',
    mode: 'new',
  }
  vi.spyOn(drafts, 'draftOfPane').mockReturnValue(draft as never)
  let finish = () => {}
  const created = vi
    .spyOn(starts, 'startDraftThread')
    .mockImplementation(() => new Promise<void>((resolve) => (finish = resolve)))
  const accept = (chatId: string) => act(async () => created.mock.calls[0]![0].onCreated?.(chatId))
  return { created, accept, finish: () => act(async () => finish()) }
}

async function sendThenPark() {
  const create = holdCreate()
  const first = render(pane())
  await type('fix the bug')
  fireEvent.click(start())
  first.unmount()
  return create
}

beforeEach(async () => {
  setDevice('computer')
  catalog.providers = [agent]
  localStorage.clear()
  await forgetDraftFiles('draft-1')
  useDraftSendingStore.setState({}, true)
  resetWindowPaneStoreForTests()
  vi.restoreAllMocks()
  vi.useRealTimers()
})

describe('DraftChatPane', () => {
  it('tells the phone the room of the bar while the draft is shown', () => {
    expect(dockRoomsDuring(() => render(pane()).unmount())).toEqual([100, 0])
  })

  it('draws the contributed footer between the pickers and the attach and start buttons', () => {
    const field = {
      id: 'name',
      label: 'Branch name',
      kind: { kind: 'text' as const },
      required: false,
    }
    useFooterFeed.setState({ footers: [{ extensionId: 'git', fields: [field], submit: 'git.go' }] })
    render(pane())

    const chip = screen.getByRole('textbox', { name: 'Branch name' })
    const follows = (node: HTMLElement) =>
      Boolean(chip.compareDocumentPosition(node) & Node.DOCUMENT_POSITION_FOLLOWING)
    expect(follows(screen.getByRole('button', { name: 'Add to this message' }))).toBe(true)
    expect(follows(start())).toBe(true)
    useFooterFeed.setState({ footers: [] })
  })

  it.each([
    ['modal', 1],
    ['pane', 0],
  ] as const)(
    'asks for the height its text needs only in the modal, here the %s',
    (surface, asks) => {
      const observed = observeResizes()
      const onHeight = vi.fn()
      vi.spyOn(HTMLElement.prototype, 'getBoundingClientRect').mockReturnValue(rect as DOMRect)
      render(pane({ surface, onHeight }))

      act(() => observed.get(document.querySelector('.thread-sheet')!)!([], {} as ResizeObserver))

      expect(onHeight).toHaveBeenCalledTimes(asks)
      vi.unstubAllGlobals()
    },
  )

  it('names the chord that starts the thread, since Enter alone adds a line here', async () => {
    render(pane())
    await type('hello')

    await userEvent.hover(start())
    expect(await screen.findByText(`Send — ${formatChord('mod+enter')}`)).toBeInTheDocument()
    expect(screen.queryByText('Send — Enter')).toBeNull()
  })

  it('draws the model chip inside the scope the chat pane styles it under', () => {
    render(pane())
    const chip = screen.getByRole('button', { name: /Agent:/ })
    expect(chip.closest('.agent-chat-pane')).not.toBeNull()
    expect(screen.getByRole('group', { name: 'New thread' })).toContainElement(chip)
  })

  it('defaults to an enabled agent that is installed, not the first enabled one', () => {
    const missing = { ...agent, id: 'missing', displayName: 'Missing', connected: false }
    const off = { ...agent, id: 'off', displayName: 'Off', enabled: false }
    catalog.providers = [missing, off, agent]
    render(pane())
    expect(screen.getByRole('button', { name: /Agent:/ })).toHaveAccessibleName(/Agent A/)
  })

  it('offers to start only once something is typed, under no hint rows', async () => {
    setDevice('phone')
    render(pane())
    expect(screen.queryByText(/^(goal|where|keep)$/i)).not.toBeInTheDocument()
    expect(box()).not.toHaveAccessibleDescription()
    expect(start()).toBeDisabled()
    await type('fix the bug')
    expect(start()).toBeEnabled()
  })

  it.each([
    ['the area below the text', '.thread-doc', 0, 300, true],
    ['the sheet around the text', '.thread-sheet', 0, 300, true],
    ['a scrollbar with its own width', '.thread-doc', 15, 590, false],
    ['an overlay scrollbar', '.thread-doc', 0, 592, false],
    ['the text', '[role="textbox"]', 0, 300, false],
  ])('takes the cursor to the message on a press on %s', (_name, at, bar, x, taken) => {
    vi.spyOn(HTMLElement.prototype, 'offsetWidth', 'get').mockReturnValue(600)
    vi.spyOn(HTMLElement.prototype, 'clientWidth', 'get').mockReturnValue(600 - bar)
    render(pane({ isActive: false }))
    const target = document.querySelector(at)!
    const press = createEvent.mouseDown(target)
    Object.defineProperty(press, 'offsetX', { value: x })
    expect(fireEvent(target, press)).toBe(!taken)
    expect(document.activeElement === box()).toBe(taken)
  })
  it('keeps what was typed across a remount of the same draft', async () => {
    const first = render(pane())
    await type('fix the bug')
    first.unmount()

    render(pane())

    expect(boxText()).toBe('# fix the bug')
  })

  const paste = (text: string) =>
    act(async () =>
      grabbed.editor!.tf.insertData({
        getData: (kind: string) => (kind === 'text/plain' ? text : ''),
        types: ['text/plain'],
        files: [],
        items: [],
      } as never),
    )
  const lines = async (broke: 'insertBreak' | 'insertSoftBreak') => {
    await type('fix the bug')
    await act(async () => grabbed.editor!.tf[broke]())
    await type('details')
  }

  it.each([
    ['one line as a heading', () => type('fix the bug'), '# fix the bug'],
    ['Enter as a body paragraph', () => lines('insertBreak'), '# fix the bug\n\ndetails'],
    [
      'a line break inside the heading',
      () => lines('insertSoftBreak'),
      'fix the bug\ndetails\n=======',
    ],
    ['a pasted block as one heading', () => paste('one\ntwo\nthree'), 'one\ntwo\nthree\n====='],
    ['pasted paragraphs under a heading', () => paste('one\n\ntwo'), '# one\n\ntwo'],
    ['a pasted list under its first item', () => paste('- one\n- two'), '# one\n\n- two'],
    ['a slash command as typed', () => type('/compact now'), '/compact now'],
  ])('sends and stores %s', async (_, write, text) => {
    const promoted = vi.spyOn(promote, 'promoteDraftThread').mockResolvedValue(true)
    const view = render(pane())
    await write()
    view.unmount()
    expect(readDraft('draft-1')).toBe(text)

    render(pane())
    await act(async () => fireEvent.click(start()))

    expect(promoted.mock.calls[0]![1]).toMatchObject({ text })
  })

  it.each([
    ['modal', pipKeys, 'pip'],
    ['pane', { ctrlKey: true, shiftKey: true }, 'pip'],
    ['welcome', { metaKey: true }, undefined],
  ] as const)('sends from the %s composer on %o placed %s', async (surface, keys, placement) => {
    const promoted = vi.spyOn(promote, 'promoteDraftThread').mockResolvedValue(true)
    render(pane({ surface }))
    await type('fix the bug')
    await pressSend(keys)
    expect(promoted.mock.calls[0]![1].placement).toBe(placement)
  })

  it('dismisses on Escape only when nothing inside took the key', async () => {
    const onDismiss = vi.fn()
    render(pane({ surface: 'modal', onDismiss }))
    fireEvent.keyDown(box(), { key: 'Escape' })
    expect(onDismiss).toHaveBeenCalledOnce()

    fireEvent.click(screen.getByRole('button', { name: /Agent:/ }))
    fireEvent.keyDown(screen.getByPlaceholderText('Search models…'), { key: 'Escape' })

    expect(onDismiss).toHaveBeenCalledOnce()
  })

  it('leaves the keyboard alone when mounted in another pane', () => {
    render(pane({ isActive: false }))

    expect(box()).not.toHaveFocus()
  })

  it('takes focus each time it becomes active', async () => {
    const view = render(pane())
    expect(box()).toHaveFocus()

    await act(async () => view.rerender(pane({ isActive: false })))
    act(() => grabbed.editor!.tf.blur())
    expect(box()).not.toHaveFocus()
    await act(async () => view.rerender(pane()))

    expect(box()).toHaveFocus()
  })

  const morningThenAnyDraw = () => {
    vi.useFakeTimers({ toFake: ['Date'] })
    vi.setSystemTime(new Date(2026, 10, 25, 9))
    const random = vi.spyOn(Math, 'random').mockReturnValue(0.999)
    random.mockReturnValueOnce(0.5).mockReturnValueOnce(0)
  }

  it('keeps its greeting through typing and focus, and picks another once reopened', async () => {
    morningThenAnyDraw()
    const view = render(pane())
    expect(await screen.findByText("Morning. What's first?")).toBeInTheDocument()

    await type('x')
    await act(async () => grabbed.editor!.tf.deleteBackward('character'))
    await act(async () => view.rerender(pane({ isActive: false })))
    await act(async () => view.rerender(pane()))
    expect(await screen.findByText("Morning. What's first?")).toBeInTheDocument()

    await act(async () => view.rerender(pane({ isActive: false, isVisible: false })))
    await act(async () => view.rerender(pane()))
    expect(await screen.findByText('Who hurt the build?')).toBeInTheDocument()
  })

  it('picks nothing for a composer mounted hidden until it is first shown', async () => {
    morningThenAnyDraw()
    const view = render(pane({ isActive: false, isVisible: false }))
    expect(Math.random).not.toHaveBeenCalled()

    await act(async () => view.rerender(pane()))

    expect(await screen.findByText("Morning. What's first?")).toBeInTheDocument()
  })

  it.each([
    ['leaves the keyboard down for fingers', 'phone', false],
    ['puts the desktop caret in the box', 'computer', true],
  ] as const)('%s when it becomes active', async (_name, device, focused) => {
    setDevice(device)
    const view = render(pane({ isActive: false }))
    act(() => grabbed.editor!.tf.blur())
    await act(async () => view.rerender(pane()))
    expect(document.activeElement === box()).toBe(focused)
  })

  it.each([
    ['hands the keyboard to the message box', 'computer', false, true],
    ['leaves a keyboard down that was put away', 'phone', false, false],
    ['keeps the keyboard that was up', 'phone', true, true],
  ] as const)('%s after a footer choice', async (_name, device, isWrittenIn, comesBack) => {
    setDevice(device)
    const shell = device === 'phone' ? enterSheetShell('places') : undefined
    offerTrees()
    render(pane())
    act(() => (isWrittenIn ? grabbed.editor!.tf.focus() : box().blur()))

    await userEvent.click(screen.getByRole('button', { name: 'Where' }))
    const pick = () => userEvent.click(screen.getByRole('option', { name: 'this worktree' }))
    await (shell ? shell.answer({ kind: 'pickPlace', place: 'tree' }) : pick())
    expect(document.activeElement === box()).toBe(comesBack)
    useFooterFeed.setState({ footers: [] })
    leaveSheetShell()
  })

  it('keeps the prompt on screen while it is sending and after a refusal', async () => {
    let refuse = () => {}
    vi.spyOn(promote, 'promoteDraftThread').mockImplementation(
      () => new Promise<boolean>((resolve) => (refuse = () => resolve(false))),
    )
    render(pane())
    await type('fix the bug')
    fireEvent.click(start())
    expect(boxText()).toBe('# fix the bug')
    await type('and add a test')
    await act(async () => refuse())
    expect(boxText()).toBe('# fix the bugand add a test')
  })

  it('lists chosen files, removes one, and refuses one over 25 MB', async () => {
    render(pane())
    const huge = new File(['x'], 'huge.bin')
    Object.defineProperty(huge, 'size', { value: 25 * 1024 * 1024 + 1 })

    choose(notes(), huge, new File(['x'], 'b.txt'))

    expect(screen.getByRole('alert')).toHaveTextContent('huge.bin is too large, the limit is 25 MB')
    expect(screen.queryByRole('button', { name: 'Remove huge.bin' })).not.toBeInTheDocument()
    fireEvent.click(await screen.findByRole('button', { name: 'Remove a.txt' }))
    await waitFor(() => expect(screen.queryByText('a.txt')).not.toBeInTheDocument())
    expect(screen.getByText('b.txt')).toBeInTheDocument()
  })

  it('opens the file picker from the plus', async () => {
    render(pane())
    const opened = vi.spyOn(screen.getByLabelText('Attach files') as HTMLInputElement, 'click')

    await userEvent.click(screen.getByRole('button', { name: 'Add to this message' }))
    await userEvent.click(await screen.findByRole('menuitem', { name: /attach files/i }))
    expect(opened).toHaveBeenCalledOnce()
  })

  it('keeps chosen files across a remount and sends them with the prompt', async () => {
    holdCreate()
    const spy = vi.spyOn(promote, 'promoteDraftThread')
    const first = render(pane())
    choose(notes())
    first.unmount()
    render(pane())
    await screen.findByText('a.txt')
    await type('fix the bug')

    fireEvent.click(start())

    expect(spy.mock.calls[0]![1].files).toMatchObject([{ name: 'a.txt' }])
    expect(screen.getByText('a.txt')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Add to this message' })).toBeDisabled()
    fireEvent.click(screen.getByRole('button', { name: 'Remove a.txt' }))
    expect(screen.getByText('a.txt')).toBeInTheDocument()
    await pasteEvent(png())
    expect(listed('image.png')).toHaveLength(0)
  })

  it('holds pasted images and a shell-dropped path, then sends them once the thread exists', async () => {
    const ref = 'chats/c1/attachments/image.png'
    const upload = vi
      .spyOn(uploads, 'uploadChatAttachment')
      .mockResolvedValue({ ref, filename: 'image.png', size: 1, contentType: 'image/png' })
    const sent = vi.spyOn(sender, 'sendPrompt').mockReturnValue({ ok: true })
    const create = holdCreate()
    render(pane())
    const images = [png(), png()]

    for (const image of images) await pasteEvent(image)
    fireEvent.dragOver(box(), { dataTransfer: { types: ['Files'], files: [] } })
    deliverShellFileDrop({ x: 0, y: 0 }, ['/Users/me/b.txt'])

    await waitFor(() => expect(listed('image.png')).toHaveLength(2))
    expect(await screen.findByRole('button', { name: 'Remove b.txt' })).toBeInTheDocument()
    expect(upload).not.toHaveBeenCalled()
    expect(start()).toBeEnabled()
    await pressSend()
    await create.accept('c1')

    const held = [...images.map((file) => ({ file })), { path: '/Users/me/b.txt', name: 'b.txt' }]
    expect(upload.mock.calls.map(([options]) => options.input)).toEqual(held)
    const link = `![image.png](${ref})`
    expect(sent.mock.calls[0]![2].text.trim()).toBe(`${link}\n\n${link}\n\n${link}`)
  })

  it('holds a dropped file and a pasted text too large to sit inline', async () => {
    render(pane())
    const dataTransfer = { types: ['Files'], files: [notes()] }

    expect(fireEvent.dragOver(box(), { dataTransfer })).toBe(false)
    fireEvent.drop(box(), { dataTransfer })
    await pasteEvent(undefined, 'x'.repeat(32 * 1024 + 1))

    await waitFor(() => expect(listed('pasted.txt')).toHaveLength(1))
    expect(listed('a.txt')).toHaveLength(1)
    expect(boxText()).toBe('')
    await pasteEvent(undefined, 'x'.repeat(500))
    const handle = screen.getByRole('button', { name: 'Reorder this attachment' })
    expect(handle).toHaveAccessibleDescription('Drag the handle to move this attachment.')
  })

  it('opens the new chat on its terminal from the strip, keeping the box as the chat’s draft', async () => {
    setDevice('phone')
    const spy = vi.spyOn(promote, 'promoteDraftThread').mockResolvedValue(true)
    render(pane())
    await type('fix the bug')
    expect(screen.getByRole('tab', { name: 'Chat' }).getAttribute('aria-selected')).toBe('true')
    await act(async () => {
      fireEvent.click(screen.getByRole('tab', { name: 'Terminal' }))
    })

    expect(spy).toHaveBeenCalledOnce()
    const [paneId, prompt] = spy.mock.calls[0]!
    expect(paneId).toBe('p1')
    expect(prompt).toMatchObject({ presentation: 'terminal', text: '' })
    expect(boxText()).toContain('fix the bug')
  })

  it('cannot send the draft again from a pane remounted mid-send', async () => {
    const create = holdCreate()
    const promoted = vi.spyOn(promote, 'promoteDraftThread')
    const first = render(pane())
    await type('fix the bug')
    await pressSend()
    expect(create.created).toHaveBeenCalledOnce()
    first.unmount()
    render(pane())
    expect(screen.getByRole('button', { name: 'Sending' })).toBeDisabled()
    expect(screen.getByRole('button', { name: 'Add to this message' })).toBeDisabled()
    await type('and again')
    await pressSend()
    await pressSend(pipKeys)
    expect(promoted).toHaveBeenCalledOnce()
    expect(create.created).toHaveBeenCalledOnce()
    expect(box().getAttribute('contenteditable')).toBe('false')
    expect(boxText()).toBe('# fix the bug\n\nand again')
    await create.finish()
    expect(screen.getByRole('button', { name: 'Add to this message' })).toBeEnabled()
  })

  it('keeps the prompt of a create refused after a remount, with what was typed there', async () => {
    const create = await sendThenPark()
    render(pane())
    act(() => box().blur())
    await create.finish()
    await waitFor(() => expect(box()).toHaveFocus())
    await type('and add a test')
    expect(boxText()).toBe('# fix the bug\n\nand add a test')
  })

  it('gives the cursor back after a refused pop-out start', async () => {
    const create = holdCreate()
    render(pane())
    await type('fix the bug')
    await pressSend(pipKeys)
    act(() => box().blur())
    await create.finish()
    await waitFor(() => expect(box()).toHaveFocus())
  })

  it('keeps the prompt of a create refused while parked for the next mount', async () => {
    const create = await sendThenPark()
    await create.finish()
    render(pane())

    expect(boxText()).toBe('# fix the bug')
  })

  it.each([
    ['another chat', { draftId: 'c9' }],
    ['nothing', null],
  ])('keeps the prompt of a create refused once its pane holds %s', async (_, held) => {
    const create = await sendThenPark()
    vi.mocked(drafts.draftOfPane).mockReturnValue(held as never)

    await create.finish()
    render(pane())

    expect(boxText()).toBe('# fix the bug')
  })

  const draftViews = () => {
    return { viewOrder: windowPaneStore.getState().viewOrder }
  }

  it('leaves a still open draft view as it is when its prompt is refused', async () => {
    seedChatPaneRecord(windowPaneStore, 'p1', 'draft-1', null)
    const create = await sendThenPark()
    const before = draftViews().viewOrder

    await create.finish()

    expect(draftViews().viewOrder).toEqual(before)
  })

  it('carries the words typed after a remount to the new chat', async () => {
    seedChatPaneRecord(windowPaneStore, 'p1', 'draft-1', null)
    vi.spyOn(sender, 'sendPrompt').mockReturnValue({ ok: true })
    const create = await sendThenPark()
    render(pane())
    await type('and add a test')

    const [{ draft, sent, presentation }] = create.created.mock.calls[0]!
    act(() => drafts.acceptDraft(draft, 'c1', '# fix the bug', presentation))
    act(() => drafts.showSentThread(draft, 'c1', { text: sent, presentation }))
    await create.accept('c1')

    expect(readDraft('c1')).toBe('and add a test')
  })

  it('offers no second start while the draft is sending, whatever is typed', async () => {
    holdCreate()
    render(pane())
    await type('fix the bug')
    fireEvent.click(start())

    await type('and again')

    expect(screen.queryByRole('button', { name: 'Start thread' })).not.toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Sending' })).toBeDisabled()
  })

  it('stays up on an Escape that ends a composition, and while it is sending', async () => {
    holdCreate()
    const onDismiss = vi.fn()
    render(pane({ surface: 'modal', onDismiss }))
    fireEvent.keyDown(box(), { key: 'Escape', isComposing: true })
    expect(onDismiss).not.toHaveBeenCalled()
    fireEvent.keyDown(box(), { key: 'Escape', keyCode: 229 })
    expect(onDismiss, 'WebKit ends the composition first').not.toHaveBeenCalled()

    await type('fix the bug')
    fireEvent.click(start())
    fireEvent.keyDown(box(), { key: 'Escape' })

    expect(onDismiss).not.toHaveBeenCalled()
  })

  it('does not start on an Enter that ends a composition', async () => {
    const { created } = holdCreate()
    render(pane())
    await type('fix the bug')

    await act(async () => {
      Object.defineProperty(box(), 'isContentEditable', { value: true, configurable: true })
      fireEvent.keyDown(box(), { key: 'Enter', metaKey: true, keyCode: 229 })
    })

    expect(created).not.toHaveBeenCalled()
  })

  it('keeps the picked permission level across a remount and starts the thread with it', async () => {
    holdCreate()
    const promoted = vi.spyOn(promote, 'promoteDraftThread')
    const chip = () => screen.getByTestId('chat-permission-level-chip')
    const first = render(pane())
    fireEvent.click(chip())
    fireEvent.click(screen.getByRole('menuitemradio', { name: /^Trusted/ }))
    first.unmount()

    render(pane())
    expect(chip()).toHaveTextContent('Trusted')
    await type('fix the bug')
    fireEvent.click(start())

    expect(promoted.mock.calls[0]![1]).toMatchObject({ permissionLevel: 'trusted' })
  })
})
