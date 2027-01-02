import { act, createRef } from 'react'
import { fireEvent, render, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, beforeEach, describe, expect, it, vi, type MockInstance } from 'vitest'
import { setDevice } from '@/__tests__/__fixtures__/shell/set-device'
import { askItem } from '@/__tests__/__fixtures__/transcript/ledger-rows'
import * as uploadApi from '@/features/agent/api/upload/upload-chat-attachment'
import type { UploadedChatAttachment } from '@/features/agent/api/upload/uploaded-chat-attachment'
import { DndScope } from '@/features/agent/chat/dock/dnd-scope'
import { AgentComposer } from '@/features/agent/composer/agent-composer'
import type { ChatMarkdownEditorHandle } from '@/features/agent/composer/plate/editor/chat-markdown-editor-handle'
import * as fileDrop from '@/features/file-system/file-drop'
import * as reports from '@/__tests__/__fixtures__/daemon/reports'

type AgentComposerProps = Parameters<typeof AgentComposer>[0]

let upload: MockInstance<typeof uploadApi.uploadChatAttachment>
let dropHook: MockInstance<typeof fileDrop.useFileDrop>
let toastError: ReturnType<typeof reports.watchToasts>

beforeEach(() => {
  localStorage.clear()
  upload = vi.spyOn(uploadApi, 'uploadChatAttachment')
  dropHook = vi.spyOn(fileDrop, 'useFileDrop').mockReturnValue(false)
  toastError = reports.watchToasts()
  vi.spyOn(document, 'hasFocus').mockReturnValue(true)
})

afterEach(() => vi.restoreAllMocks())

function uploaded(ref: string, filename: string, contentType: string): UploadedChatAttachment {
  return { ref, filename, size: 10, contentType }
}

function baseProps(editorRef: AgentComposerProps['editorRef']): AgentComposerProps {
  return {
    wsId: 'w1',
    chatId: 'c1',
    asks: [],
    providerLabel: 'Provider A',
    live: true,
    working: false,
    compacting: false,
    sending: false,
    submitUnavailable: false,
    canStop: false,
    placement: 'dock',
    focused: true,
    greeting: 'What needs doing?',
    editorRef,
    slashOpen: false,
    onShapeChange: vi.fn(),
    onKeyDown: vi.fn(),
    onSend: vi.fn(),
    onStop: vi.fn(),
    onMentionThread: vi.fn(),
    onOpenTerminal: vi.fn(),
  }
}

function draw(overrides: Partial<AgentComposerProps> = {}, { dnd = false } = {}) {
  const editorRef = createRef<ChatMarkdownEditorHandle>()
  const props: AgentComposerProps = { ...baseProps(editorRef), ...overrides }
  const tree = (more: Partial<AgentComposerProps>) =>
    dnd ? (
      <DndScope>
        <AgentComposer {...props} {...more} />
      </DndScope>
    ) : (
      <AgentComposer {...props} {...more} />
    )
  const result = render(tree({}))
  return {
    ...result,
    pill: () => result.container.querySelector('.pill')!,
    markdown: () => editorRef.current?.getMarkdown() ?? '',
    load: (text: string) => act(async () => editorRef.current?.setMarkdown(text)),
    rerenderWith: (more: Partial<AgentComposerProps>) => result.rerender(tree(more)),
  }
}

async function openPlus(item: RegExp) {
  const user = userEvent.setup()
  await user.click(screen.getByRole('button', { name: /add to this message/i }))
  await user.click(await screen.findByRole('menuitem', { name: item }))
  return user
}

describe('AgentComposer', () => {
  it('passes sending through to the handle as an input', () => {
    const { container } = draw({ sending: true })

    expect(container.querySelector('[data-flicker-spinner]')).toBeInTheDocument()
  })

  it('takes no typing, no send and no inserted text while locked', async () => {
    const view = draw()
    await view.load('held words')

    view.rerenderWith({ locked: true })

    expect(view.pill().querySelector('[data-slate-editor]')).toHaveAttribute(
      'contenteditable',
      'false',
    )
    expect(screen.getByRole('button', { name: 'Sending', hidden: true })).toBeDisabled()
    expect(view.pill().querySelector('[data-slate-editor]')?.closest('[inert]')).not.toBeNull()
    expect(
      screen.getByRole('button', { name: 'Sending', hidden: true }).closest('[inert]'),
    ).not.toBeNull()
    await view.load('something else')
    expect(view.markdown()).toBe('held words')

    view.rerenderWith({ locked: false })
    expect(screen.getByRole('button', { name: 'Send prompt' })).toBeEnabled()
    await view.load('something else')
    expect(view.markdown()).toBe('something else')
  })

  it('enables send from the editor shape, and sends on a click', async () => {
    const onSend = vi.fn()
    const { load } = draw({ onSend })
    expect(screen.getByRole('button', { name: 'Send prompt' })).toBeDisabled()

    await load('hi')
    fireEvent.click(screen.getByRole('button', { name: 'Send prompt' }))

    expect(onSend).toHaveBeenCalledTimes(1)
    await load('')
    expect(screen.getByRole('button', { name: 'Send prompt' })).toBeDisabled()
  })

  it('uploads via the attach-file modal and inserts the markdown into the field', async () => {
    upload.mockResolvedValueOnce(
      uploaded('chats/c1/attachments/x-notes.txt', 'notes.txt', 'text/plain'),
    )
    const { markdown } = draw()

    await openPlus(/attach files/i)
    fireEvent.change(screen.getByLabelText('Choose files'), {
      target: { files: [new File(['hi'], 'notes.txt', { type: 'text/plain' })] },
    })
    await screen.findByText(/Uploaded/)
    fireEvent.click(screen.getByRole('button', { name: /^Attach 1 file/ }))

    await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull())
    await waitFor(() =>
      expect(markdown()).toContain('[notes.txt](chats/c1/attachments/x-notes.txt)'),
    )
  })

  it('renders every pending choice instead of the field', () => {
    draw({ asks: [askItem({ id: 'k1' }), askItem({ id: 'k2', seq: 2, toolName: 'Write' })] })

    expect(screen.getAllByTestId('agent-choice-prompt')).toHaveLength(2)
    expect(screen.queryByRole('textbox')).toBeNull()
    expect(screen.queryByRole('button', { name: 'Send prompt' })).toBeNull()
  })

  it('keeps what was typed while an ask holds the bar, and gives the box focus back', async () => {
    const { load, markdown, rerenderWith } = draw()
    await load('half a thought')

    rerenderWith({ asks: [askItem({ turnId: 't1' })] })
    expect(screen.queryByRole('textbox')).toBeNull()
    act(() => screen.getAllByRole('button')[0]?.focus())
    rerenderWith({ asks: [] })

    expect(screen.getByRole('textbox', { name: 'Message the agent' })).toHaveFocus()
    expect(markdown()).toBe('half a thought')
  })

  it('leaves focus where the person moved it when an ask goes', async () => {
    const { load, rerenderWith } = draw()
    await load('half a thought')
    rerenderWith({ asks: [askItem({ turnId: 't1' })] })
    const outside = document.body.appendChild(document.createElement('input'))
    act(() => outside.focus())

    rerenderWith({ asks: [] })

    expect(outside).toHaveFocus()
    outside.remove()
  })

  it('keeps the field mounted while compacting, queuing behind the busy provider', () => {
    draw({ compacting: true })

    expect(screen.getByRole('textbox', { name: 'Message the agent' })).toBeInTheDocument()
  })

  it.each([
    ['docked from the start', 'dock'],
    ['docked after its first message leaves the document', 'document'],
  ] as const)(
    'takes its multiline shape in the same turn the field is measured, %s',
    (_name, placement) => {
      const observers: Array<() => void> = []
      vi.stubGlobal(
        'ResizeObserver',
        class {
          constructor(report: () => void) {
            observers.push(report)
          }
          observe() {}
          unobserve() {}
          disconnect() {}
        },
      )
      const { pill, rerenderWith } = draw({ placement })
      rerenderWith({ placement: 'dock' })
      vi.spyOn(HTMLElement.prototype, 'getBoundingClientRect').mockReturnValue({
        height: 60,
        width: 0,
      } as DOMRect)

      for (const report of observers) report()

      expect(pill()).toHaveAttribute('data-multi')
      vi.unstubAllGlobals()
    },
  )

  it('takes its multiline shape in a chat that started as a blank document', () => {
    const observers: Array<() => void> = []
    vi.stubGlobal(
      'ResizeObserver',
      class {
        constructor(report: () => void) {
          observers.push(report)
        }
        observe() {}
        unobserve() {}
        disconnect() {}
      },
    )
    const { pill, rerenderWith } = draw({ placement: 'document' })
    rerenderWith({ placement: 'dock' })
    vi.spyOn(HTMLElement.prototype, 'getBoundingClientRect').mockReturnValue({
      height: 60,
      width: 0,
    } as DOMRect)

    for (const report of observers) report()

    expect(pill()).toHaveAttribute('data-multi')
    vi.unstubAllGlobals()
  })

  it('places the same editor in the document with its own controls and banner', () => {
    draw({ placement: 'document', controls: <span data-testid="chips" /> })

    expect(screen.getByRole('textbox', { name: 'Describe the change' })).toBeInTheDocument()
    expect(screen.getByTestId('agent-empty-document')).toContainElement(screen.getByTestId('chips'))
    expect(screen.getByRole('button', { name: /add to this message/i })).toBeInTheDocument()
  })
})

describe('AgentComposer drag-and-drop', () => {
  const drop = (target: Element, files: File[]) =>
    fireEvent.drop(target, { dataTransfer: { types: ['Files'], files } })

  const outlined = (surface: HTMLElement) => surface.querySelector('[data-drop-outline]') !== null

  it.each([
    [false, true],
    [true, false],
  ])('outlines the whole chat surface while a file is over it, locked %s', (locked, shown) => {
    dropHook.mockReturnValue(true)
    const surface = document.createElement('section')
    draw({ surface, locked })

    expect(outlined(surface)).toBe(shown)
  })

  it('takes a host drop anywhere on the chat surface, not only on the composer', async () => {
    upload.mockResolvedValue(uploaded('chats/c1/attachments/z-c.txt', 'c.txt', 'text/plain'))
    const surface = document.createElement('section')
    draw({ surface })

    const registered = dropHook.mock.calls.at(-1)?.[0].current
    await act(async () => dropHook.mock.calls.at(-1)?.[1](['/Users/me/c.txt']))

    expect(registered).toBe(surface)
    expect(upload).toHaveBeenCalledWith({
      wsId: 'w1',
      chatId: 'c1',
      input: { path: '/Users/me/c.txt' },
    })
  })

  it('ignores a drop that carries no files', () => {
    const { pill } = draw()

    fireEvent.drop(pill(), { dataTransfer: { types: ['text/plain'], files: [] } })

    expect(upload).not.toHaveBeenCalled()
  })

  it('uploads a dropped image and inserts image markdown', async () => {
    upload.mockResolvedValue(uploaded('chats/c1/attachments/x-a.png', 'a.png', 'image/png'))
    const { pill, markdown } = draw({}, { dnd: true })
    const file = new File(['bytes'], 'a.png', { type: 'image/png' })

    fireEvent.dragOver(pill(), { dataTransfer: { types: ['Files'] } })
    drop(pill(), [file])

    await waitFor(() =>
      expect(upload).toHaveBeenCalledWith({ wsId: 'w1', chatId: 'c1', input: { file } }),
    )
    await waitFor(() => expect(markdown()).toContain('![a.png](chats/c1/attachments/x-a.png)'))
  })

  it('uploads a file dropped over the document placement', async () => {
    upload.mockResolvedValue(uploaded('chats/c1/attachments/y-b.pdf', 'b.pdf', 'application/pdf'))
    const { markdown } = draw({ placement: 'document' })
    const file = new File(['bytes'], 'b.pdf', { type: 'application/pdf' })

    drop(screen.getByTestId('agent-empty-document'), [file])

    await waitFor(() => expect(markdown()).toContain('[b.pdf](chats/c1/attachments/y-b.pdf)'))
  })

  it('resolves a small, well-formed dropped CSV inline as a markdown table, without uploading', async () => {
    const { pill, markdown } = draw()

    drop(pill(), [new File(['name,age\nAda,36\n'], 'people.csv', { type: 'text/csv' })])

    await waitFor(() => expect(markdown()).toContain('| name | age |'))
    expect(upload).not.toHaveBeenCalled()
  })

  it('drops a CSV onto the real editable node without duplicating its raw text anywhere in the document', async () => {
    const { container, markdown } = draw()
    const editable = container.querySelector('[data-slate-editor]')!
    const csvText = 'name,age\nAda,36\n'
    const file = new File([csvText], 'people.csv', { type: 'text/csv' })
    const dataTransfer = {
      types: ['Files', 'text/plain'],
      files: [file],
      items: [],
      getData: (type: string) => (type === 'text/plain' ? csvText : ''),
    }
    document.caretRangeFromPoint = () => {
      const range = document.createRange()
      range.setStart(editable, 0)
      range.collapse(true)
      return range
    }

    const dropEvent = new Event('drop', { bubbles: true, cancelable: true })
    Object.defineProperty(dropEvent, 'dataTransfer', { value: dataTransfer, configurable: true })
    Object.defineProperty(dropEvent, 'clientX', { value: 1, configurable: true })
    Object.defineProperty(dropEvent, 'clientY', { value: 1, configurable: true })
    fireEvent(editable, dropEvent)

    await waitFor(() => expect(markdown()).toContain('| name | age |'))
    expect(upload).not.toHaveBeenCalled()
    const cells = container.querySelectorAll('td, th')
    expect(Array.from(cells).map((cell) => cell.textContent)).toEqual(['name', 'age', 'Ada', '36'])
    expect(markdown()).not.toContain('name,age')
    expect(markdown().match(/\bAda\b/g)).toHaveLength(1)
  })

  it('falls through to uploading a CSV that is too malformed to inline', async () => {
    upload.mockResolvedValue(
      uploaded('chats/c1/attachments/x-ragged.csv', 'ragged.csv', 'text/csv'),
    )
    const { pill, markdown } = draw()
    const file = new File(['a,b\n1\n'], 'ragged.csv', { type: 'text/csv' })

    drop(pill(), [file])

    await waitFor(() =>
      expect(upload).toHaveBeenCalledWith({ wsId: 'w1', chatId: 'c1', input: { file } }),
    )
    await waitFor(() =>
      expect(markdown()).toContain('[ragged.csv](chats/c1/attachments/x-ragged.csv)'),
    )
  })

  it('uploads a dropped non-image file and inserts link markdown', async () => {
    upload.mockResolvedValue(uploaded('chats/c1/attachments/y-b.pdf', 'b.pdf', 'application/pdf'))
    const { pill, markdown } = draw()

    drop(pill(), [new File(['bytes'], 'b.pdf', { type: 'application/pdf' })])

    await waitFor(() => expect(markdown()).toContain('[b.pdf](chats/c1/attachments/y-b.pdf)'))
    expect(markdown()).not.toContain('![b.pdf]')
  })

  it('uploads each host path the shell reports', async () => {
    upload.mockResolvedValue(uploaded('chats/c1/attachments/z-c.txt', 'c.txt', 'text/plain'))
    const { markdown } = draw()

    const onDrop = dropHook.mock.calls.at(-1)?.[1]
    await act(async () => onDrop?.(['/Users/me/c.txt']))

    expect(upload).toHaveBeenCalledWith({
      wsId: 'w1',
      chatId: 'c1',
      input: { path: '/Users/me/c.txt' },
    })
    await waitFor(() => expect(markdown()).toContain('[c.txt](chats/c1/attachments/z-c.txt)'))
  })

  it.each([
    ['dropped on the page', (target: Element) => drop(target, [new File(['x'], 'b.pdf')])],
    ['reported by the host', () => dropHook.mock.calls.at(-1)?.[1](['/Users/me/c.txt'])],
  ])('refuses a file %s while locked, and says so', async (_, give) => {
    const { pill } = draw({ locked: true })
    const dataTransfer = { types: ['Files'], dropEffect: 'copy' }

    fireEvent.dragOver(pill(), { dataTransfer })
    await act(async () => give(pill()))

    expect(upload).not.toHaveBeenCalled()
    expect(pill().closest('[inert]'), 'a drop can still land on it').toBeNull()
    expect(dataTransfer.dropEffect, 'a refused effect fires no drop').toBe('copy')
    reports.expectReported(
      toastError,
      'Could not attach that file',
      'This message is still being sent. Drop the file again in a moment.',
    )
  })

  it('passes the same onDrop identity to useFileDrop across a re-render', () => {
    const { rerenderWith } = draw()
    const first = dropHook.mock.calls.at(-1)?.[1]

    rerenderWith({ working: true })

    expect(dropHook.mock.calls.at(-1)?.[1]).toBe(first)
  })

  it('surfaces a failed upload as a toast and leaves nothing of it in the box', async () => {
    upload.mockRejectedValueOnce(reports.refusal('413 Payload Too Large'))
    const { pill, markdown } = draw({}, { dnd: true })

    drop(pill(), [new File(['bytes'], 'huge.png', { type: 'image/png' })])

    await waitFor(() =>
      reports.expectReported(toastError, 'Could not attach that file', '413 Payload Too Large'),
    )
    expect(markdown()).not.toContain('blob:')
    expect(markdown()).not.toContain('huge.png')
  })

  it('an upload refused while the daemon migrates shows the migrating state', async () => {
    upload.mockRejectedValueOnce(reports.migratingRefusal())
    const { pill } = draw()

    drop(pill(), [new File(['bytes'], 'huge.png', { type: 'image/png' })])

    await waitFor(() => reports.expectMigratingShown(toastError))
  })

  it('does not throw when the composer unmounts before an in-flight upload resolves', async () => {
    let resolveUpload: ((value: UploadedChatAttachment) => void) | undefined
    upload.mockImplementation(() => new Promise((resolve) => (resolveUpload = resolve)))
    const { pill, unmount } = draw()

    drop(pill(), [new File(['bytes'], 'a.png', { type: 'image/png' })])
    unmount()

    await act(async () =>
      resolveUpload?.(uploaded('chats/c1/attachments/x-a.png', 'a.png', 'image/png')),
    )
    expect(toastError).not.toHaveBeenCalled()
  })

  it('still uploads a dropped native file over the pill with a real attachment drag source mounted', async () => {
    upload.mockResolvedValue(uploaded('chats/c1/attachments/y-b.pdf', 'b.pdf', 'application/pdf'))
    const { pill, markdown, load } = draw({}, { dnd: true })
    await load('```text-attachment:AbC123xy\nsome pasted text\n```')
    expect(screen.getByRole('button', { name: /reorder this attachment/i })).toBeInTheDocument()

    fireEvent.dragOver(pill(), { dataTransfer: { types: ['Files'] } })
    drop(pill(), [new File(['bytes'], 'b.pdf', { type: 'application/pdf' })])

    await waitFor(() => expect(markdown()).toContain('[b.pdf](chats/c1/attachments/y-b.pdf)'))
    expect(upload).toHaveBeenCalledTimes(1)
  })

  it('lets a prompt held behind a terminal wait be stopped from the signpost', () => {
    const onStop = vi.fn()
    draw({ terminalWait: { kind: 'workspace_trust' }, sending: true, canStop: true, onStop })
    fireEvent.click(screen.getByRole('button', { name: 'Stop this turn' }))
    expect(onStop).toHaveBeenCalled()
  })
})

describe('AgentComposer pill compaction rain', () => {
  it('rains behind the pill while compacting, leaving the input usable', () => {
    const { container } = draw({ compacting: true })

    expect(container.querySelector('.pill svg.rain')).not.toBeNull()
    expect(screen.getByRole('textbox')).toBeVisible()
  })

  it('draws no rain otherwise', () => {
    const { container } = draw()

    expect(container.querySelector('svg.rain')).toBeNull()
  })
})

describe('AgentComposer pressed beside the text of an empty thread', () => {
  afterEach(() => setDevice('computer'))

  it.each([
    { device: 'phone' as const, isTaken: true },
    { device: 'computer' as const, isTaken: false },
  ])('takes the focus on a $device: $isTaken', ({ device, isTaken }) => {
    setDevice(device)
    draw({ placement: 'document', focused: false })
    const page = screen.getByTestId('agent-empty-document')
    const text = within(page).getByRole('textbox')
    expect(text).not.toHaveFocus()

    fireEvent.mouseDown(text.closest('.doc')!)

    expect(document.activeElement === text).toBe(isTaken)
  })
})

describe('AgentComposer below a permission', () => {
  const options = [
    { id: 'yes', label: 'Allow', kind: 'allow' },
    { id: 'no', label: 'Deny', kind: 'deny' },
  ]
  const permission = askItem({ kind: 'tool_permission', answerable: true, options })
  const question = askItem({ kind: 'question', answerable: true, options })

  afterEach(() => setDevice('computer'))

  it.each([
    { name: 'a permission with fingers', ask: permission, device: 'phone' as const, box: true },
    { name: 'a permission with a mouse', ask: permission, device: 'computer' as const, box: false },
    { name: 'a question with fingers', ask: question, device: 'phone' as const, box: false },
  ])('keeps the box for other words: $name is $box', async ({ ask, device, box }) => {
    setDevice(device)
    draw({ asks: [ask], working: true })

    expect(screen.getByTestId('agent-choice-prompt')).toBeInTheDocument()
    expect(screen.queryByRole('textbox', { name: 'Message the agent' }) !== null).toBe(box)
    await waitFor(() => expect(screen.queryByText('Or say what to do instead…') !== null).toBe(box))
  })
})

describe('the placeholder while a turn runs', () => {
  it.each([
    { name: 'says send to a CLI that takes messages then', takesMidTurn: true, verb: 'Send' },
    { name: 'says queue to one that does not', takesMidTurn: false, verb: 'Queue' },
  ])('$name', async ({ takesMidTurn, verb }) => {
    draw({ working: true, takesMidTurn })

    expect(await screen.findByText(`${verb} a message…`)).toBeInTheDocument()
  })
})
