import { act, fireEvent, screen, waitFor } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi, type MockInstance } from 'vitest'
import type { Value } from 'platejs'
import { delta, ledger, seedFeed, spokenIn } from '@/__tests__/__fixtures__/ledger-rows'
import * as commands from '@/features/agent/api/agent-chat-commands'
import * as uploadApi from '@/features/agent/api/upload-chat-attachment'
import { deliverShellFileDrop } from '@/features/file-system/lib/tauri-file-drop'
import { useDraftSendingStore } from '@/components/layout/draft-thread'
import { writeDraft } from '@/features/agent/composer/lib/draft-persistence'
import * as reads from '@/features/agent/api/agent-chat-reads'
import * as serialization from '@/features/agent/composer/plate/chat-composer-serialization'
import * as transcriptModule from '@/features/agent/transcript/agent-transcript'
import { loadPromptStashes } from '@/features/agent/composer/lib/prompt-stash-persistence'
import { chatStore } from '@/features/agent/stores/chat-store'
import { applyFeedFrame, failFeed } from '@/features/agent/stores/feed-folds'
import { setActiveWorkspaceId } from '@/features/workspace/stores/workspace-store-registry'
import { slashCatalog } from '@/__tests__/__fixtures__/agent-chat'
import { drawChatView as draw, grabbed } from '@/__tests__/__fixtures__/agent-chat-view'

const platform = vi.hoisted(() => ({ mobile: false }))
vi.mock('@/utils/platform', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@/utils/platform')>()),
  get IS_MOBILE() {
    return platform.mobile
  },
}))

const rect = { top: 0, left: 0, right: 768, bottom: 800, width: 768, height: 800, x: 0, y: 0 }
const originalRect = HTMLElement.prototype.getBoundingClientRect

let fetchSpy: MockInstance<typeof fetch>

beforeEach(() => {
  chatStore.setState({ feeds: {}, outbox: {} })
  localStorage.clear()
  HTMLElement.prototype.getBoundingClientRect = function getBoundingClientRect() {
    return { ...rect, toJSON: () => rect } as DOMRect
  }
  fetchSpy = vi.spyOn(globalThis, 'fetch').mockResolvedValue(new Response('{}'))
  vi.spyOn(reads, 'getSlashCatalog').mockResolvedValue(slashCatalog())
})

afterEach(() => {
  platform.mobile = false
  HTMLElement.prototype.getBoundingClientRect = originalRect
  vi.restoreAllMocks()
  vi.useRealTimers()
})

const COMPOSER = /message the agent/i
const DOCUMENT = /describe the change/i
const box = (name = COMPOSER) => screen.getByRole('textbox', { name })
async function focusBox(name = COMPOSER) {
  const el = box(name)
  Object.defineProperty(el, 'isContentEditable', { value: true, configurable: true })
  await act(async () => el.focus())
  return el
}
async function type(text: string, name = COMPOSER) {
  await focusBox(name)
  await act(async () => grabbed.editor!.tf.insertText(text))
}
async function press(key: string, name = COMPOSER, modifiers: { metaKey?: boolean } = {}) {
  fireEvent.keyDown(await focusBox(name), { key, ...modifiers })
}
const markdown = () => serialization.chatValueToMarkdown(grabbed.editor!.children as Value)

const submitted = () =>
  vi
    .spyOn(commands, 'submitAgentPrompt')
    .mockResolvedValue({ runnerId: 'r1', terminalSessionId: 'pty1' })

const plainSend = (text: string) => [text, expect.any(String), '', '', '', undefined]

const transcriptReads = () =>
  fetchSpy.mock.calls.filter(([url]) => /\/(messages|activity)\b/.test(String(url)))

describe('AgentChatView', () => {
  it('locks its composer while a new thread is handing its first prompt over', async () => {
    seedFeed('c-handover', spokenIn('c-handover'))
    writeDraft('c-handover', 'held words')
    useDraftSendingStore.setState({ 'c-handover': true })
    const submit = submitted()
    draw('c-handover')

    const locked = document.querySelector<HTMLElement>('[aria-label="Message the agent"]')!
    expect(locked).toHaveAttribute('contenteditable', 'false')
    Object.defineProperty(locked, 'isContentEditable', { value: true, configurable: true })
    fireEvent.keyDown(locked, { key: 'Enter' })
    expect(submit).not.toHaveBeenCalled()

    act(() => useDraftSendingStore.setState({ 'c-handover': false }))
    expect(box()).toHaveAttribute('contenteditable', 'true')
    await press('Enter')
    expect(submit).toHaveBeenCalledOnce()
  })

  it('symptom 4: renders rows for a chat no workspace lists', async () => {
    seedFeed('c-unlisted', spokenIn('c-unlisted', 'an answer from the record'))
    draw('c-unlisted')

    expect(await screen.findByText('an answer from the record')).toBeInTheDocument()
  })

  it('symptom 4: renders the reply to a sent prompt with no transcript request', async () => {
    const submit = submitted()
    const l = ledger('c1')
    seedFeed('c1', [l.prompt('r0', 'earlier'), l.start('turn-0', 'r0'), l.end('turn-0')])
    draw('c1')

    await type('what changed?')
    await press('Enter')
    await waitFor(() => expect(submit).toHaveBeenCalledTimes(1))
    const requestId = String(submit.mock.calls[0]?.[3])

    act(() =>
      seedFeed('c1', [
        l.prompt(requestId, 'what changed?'),
        l.start('turn-1', requestId),
        l.text('turn-1', 'm1', 0, 'Two files.', true),
        l.end('turn-1'),
      ]),
    )

    expect(await screen.findByText('Two files.')).toBeInTheDocument()
    await waitFor(() => expect(screen.getAllByText('what changed?')).toHaveLength(1))
    expect(transcriptReads()).toEqual([])
  })

  it('says why a chat with rows stopped following its ledger, in place of the input', () => {
    seedFeed('c1', spokenIn('c1', 'an earlier answer'))
    draw('c1')
    expect(box()).toBeInTheDocument()

    act(() => failFeed('c1', "This chat's history could not be read"))

    expect(screen.getByText('an earlier answer')).toBeInTheDocument()
    expect(
      screen
        .getAllByRole('status')
        .some((el) => el.textContent?.includes("This chat's history could not be read")),
    ).toBe(true)
    expect(screen.queryByRole('textbox', { name: COMPOSER })).not.toBeInTheDocument()
  })

  it('keeps the composer after a failed turn, whose row says why', () => {
    const l = ledger('c1')
    const failed = { reason: 'turn_failed', kind: 'auth' }
    seedFeed('c1', [
      l.prompt('r1', 'hi'),
      l.start('turn-1', 'r1'),
      l.row('turn_failed', failed, { turnId: 'turn-1' }),
    ])
    draw('c1')

    expect(screen.getByTestId('agent-failed-reason')).toHaveTextContent('Signed out of')
    expect(box()).toBeVisible()
  })

  it('shows Stopping… in the same render as the Stop click', async () => {
    const stop = vi.spyOn(commands, 'stopChat').mockReturnValue(new Promise(() => {}))
    const l = ledger('c1', 4)
    seedFeed('c1', [...spokenIn('c1'), l.start('turn-2')])
    draw('c1')

    fireEvent.click(await screen.findByRole('button', { name: 'Stop this turn' }))

    expect(screen.getByTestId('agent-working-heading')).toHaveTextContent('Stopping…')
    expect(stop).toHaveBeenCalledWith('w1', 'c1')
    const stopped = { status: 'interrupted', reason: 'stopped' } as const
    act(() => seedFeed('c1', [l.row('turn_ended', stopped, { turnId: 'turn-2' })]))
    await waitFor(() => expect(screen.queryByText('Stopping…')).toBeNull())
    expect(screen.getByText('Interrupted · you stopped this turn')).toBeInTheDocument()
    act(() => void applyFeedFrame('c1', { type: 'row', row: l.start('turn-3') }))
    expect(screen.getByTestId('agent-activity-strip')).toBeInTheDocument()
    expect(screen.queryByText('Stopping…')).toBeNull()
  })

  it('streams a reply ahead of its rows, and holds a prompt meanwhile', async () => {
    const submit = submitted()
    seedFeed('c1', spokenIn('c1'))
    draw('c1')
    const streaming = delta('m2', 1, 'Streaming now', { turnId: 'turn-2' })
    act(() => void applyFeedFrame('c1', { type: 'delta', delta: streaming }))
    expect(await screen.findByText('Streaming now')).toBeInTheDocument()

    await type('next one')
    await press('Enter')

    expect(await screen.findByTestId('agent-queued-tray')).toHaveTextContent('next one')
    expect(screen.queryByTestId('queued-prompt')).not.toBeInTheDocument()
    expect(submit).not.toHaveBeenCalled()
  })

  it('sends a slash command the catalog cannot match, rather than swallowing Enter', async () => {
    const submit = submitted()
    seedFeed('c1', spokenIn('c1'))
    draw('c1')

    await type('/compact')
    await press('Enter')

    await waitFor(() => expect(submit).toHaveBeenCalledWith('w1', 'c1', ...plainSend('/compact')))
  })

  it('lists the commands a `/` matches in a chat with nothing in it yet', async () => {
    vi.spyOn(reads, 'getSlashCatalog').mockResolvedValue(slashCatalog([], ['help']))
    seedFeed('c1', [])
    draw('c1')
    await type('/he', DOCUMENT)
    expect(await screen.findByRole('option', { name: /help/i })).toBeVisible()
    expect(screen.getByText('Runs in the terminal')).toBeVisible()
  })

  it('takes a long first prompt in a fresh chat without an update loop', async () => {
    const submit = submitted()
    const consoleError = vi.spyOn(console, 'error')
    const lines = Array.from({ length: 60 }, (_, line) => `line ${line + 1} of the count`)
    const long = lines.join('\n\n')
    const l = ledger('c1')
    seedFeed('c1', [])
    draw('c1')

    await focusBox(DOCUMENT)
    await act(async () =>
      lines.forEach((line, n) => {
        if (n > 0) grabbed.editor!.tf.insertBreak()
        grabbed.editor!.tf.insertText(line)
      }),
    )
    await press('Enter', DOCUMENT, { metaKey: true })
    await waitFor(() => expect(submit).toHaveBeenCalledTimes(1))
    const requestId = String(submit.mock.calls[0]?.[3])
    act(() => seedFeed('c1', [l.prompt(requestId, long), l.start('turn-1', requestId)]))
    act(() => seedFeed('c1', [l.text('turn-1', 'm1', 0, '1\n2\n3', true), l.end('turn-1')]))

    expect(submit.mock.calls[0]?.[2]).toBe(`# ${long}`)
    expect(await screen.findByText(/line 60 of the count/)).toBeInTheDocument()
    expect(String(consoleError.mock.calls)).not.toMatch(/Maximum update depth/)
  })
})

describe('AgentChatView one composer', () => {
  it('symptom 7: typing re-renders neither the transcript nor serializes the draft', async () => {
    const renders = vi.spyOn(transcriptModule, 'AgentTranscript')
    seedFeed('c1', spokenIn('c1'))
    draw('c1')
    const editable = await focusBox()
    const serialize = vi.spyOn(serialization, 'chatValueToMarkdown')
    renders.mockClear()

    for (const key of 'twenty typed letters') {
      fireEvent.keyDown(editable, { key })
      const end = grabbed.editor!.api.end([])
      await act(async () => grabbed.editor!.tf.insertText(key, { at: end }))
    }

    expect(editable).toHaveTextContent('twenty typed letters')
    expect(serialize).not.toHaveBeenCalled()
    expect(renders).not.toHaveBeenCalled()
  })

  it('serializes the draft exactly once on send, without escapes it does not need', async () => {
    const submit = submitted()
    seedFeed('c1', spokenIn('c1'))
    draw('c1')
    const serialize = vi.spyOn(serialization, 'chatValueToMarkdown')
    await type('ship snake_case_file.py')

    await press('Enter')

    await waitFor(() => expect(submit).toHaveBeenCalledTimes(1))
    expect(submit.mock.calls[0]?.[2]).toBe('ship snake_case_file.py')
    expect(serialize).toHaveBeenCalledTimes(1)
  })

  it('keeps the draft typable while offline, warns above it, and refuses only the send', async () => {
    const submit = submitted()
    seedFeed('c1', spokenIn('c1'))
    draw('c1', { canSend: false, offline: true })
    expect(screen.getByTestId('agent-offline-notice')).toHaveTextContent(/offline/i)
    await type('written on the train')

    expect(grabbed.editor!.children).toHaveLength(1)
    expect(screen.getByRole('button', { name: 'Send prompt' })).toBeDisabled()
    await press('Enter')

    expect(submit).not.toHaveBeenCalled()
    expect(screen.getByRole('alert')).toHaveTextContent(/offline/i)
    expect(markdown()).toBe('written on the train')
  })

  it('symptom 5: the first prompt is typed into the one composer, which stays mounted in the dock', async () => {
    const submit = submitted()
    seedFeed('c1', [])
    draw('c1')
    const editable = box(DOCUMENT)
    expect(screen.getAllByRole('textbox')).toEqual([editable])

    await type('add a flag', DOCUMENT)
    await press('Enter', DOCUMENT, { metaKey: true })

    expect(await screen.findByTestId('queued-prompt')).toHaveTextContent('add a flag')
    await waitFor(() =>
      expect(submit).toHaveBeenCalledWith('w1', 'c1', ...plainSend('# add a flag')),
    )
    expect(screen.getAllByRole('textbox')).toEqual([box()])
    expect(box()).toBe(editable)
    expect(markdown()).toBe('')
  })

  it('attaches a host file dropped on the transcript, outlining the whole chat while it hovers', async () => {
    const upload = vi.spyOn(uploadApi, 'uploadChatAttachment').mockResolvedValue({
      ref: 'chats/c1/attachments/z-c.txt',
      filename: 'c.txt',
      size: 1,
      contentType: 'text/plain',
    })
    seedFeed('c1', spokenIn('c1', 'an answer above the composer'))
    draw('c1')
    const surface = screen.getByRole('region', { name: 'Agent chat' })
    const outlined = () => surface.querySelector('[data-drop-outline]') !== null

    fireEvent.dragOver(screen.getByText('an answer above the composer'), {
      dataTransfer: { types: ['Files'] },
    })
    const hovering = outlined()
    let taken = false
    act(() => void (taken = deliverShellFileDrop({ x: 10, y: 10 }, ['/Users/me/c.txt'])))

    expect([hovering, taken, outlined()]).toEqual([true, true, false])
    expect(upload).toHaveBeenCalledWith('w1', 'c1', { path: '/Users/me/c.txt' })
    await waitFor(() => expect(markdown()).toContain('[c.txt](chats/c1/attachments/z-c.txt)'))
  })
})

describe('AgentChatView Esc', () => {
  const heldRetract = () => {
    let answer: (value: { state: 'retracted'; text: string }) => void = () => {}
    vi.spyOn(commands, 'retractPrompt').mockReturnValue(new Promise((r) => (answer = r)) as never)
    return (value: { state: 'retracted'; text: string }) => answer(value)
  }

  it('symptom 5: Stop before the turn begins puts the retracted text back', async () => {
    const submit = submitted()
    const retract = vi
      .spyOn(commands, 'retractPrompt')
      .mockResolvedValue({ state: 'retracted', text: 'never mind' })
    const l = ledger('c1', 4)
    seedFeed('c1', spokenIn('c1'))
    draw('c1', { live: false })

    await type('never mind')
    await press('Enter')
    await waitFor(() => expect(submit).toHaveBeenCalledTimes(1))
    const requestId = String(submit.mock.calls[0]?.[3])
    act(() => seedFeed('c1', [l.prompt(requestId, 'never mind')]))
    expect(markdown()).toBe('')

    fireEvent.click(screen.getByRole('button', { name: 'Stop this turn' }))

    expect(retract).toHaveBeenCalledWith('w1', 'c1', requestId)
    await waitFor(() => expect(markdown()).toBe('never mind'))
  })

  it('puts the taken-back text after what was typed while the retract was out', async () => {
    const answer = heldRetract()
    const l = ledger('c1', 4)
    seedFeed('c1', [...spokenIn('c1'), l.prompt('r1', 'take back')])
    draw('c1')

    await press('Escape')
    await type('new thought')
    const caret = { path: [0, 0], offset: 4 }
    act(() => grabbed.editor!.tf.select(caret))
    await act(async () => answer({ state: 'retracted', text: 'take back' }))

    expect(markdown()).toBe('new thought\n\ntake back')
    expect(grabbed.editor!.selection).toEqual({ anchor: caret, focus: caret })
  })

  it('abandons a history walk on an edit that came with no key', async () => {
    const l = ledger('c1', 4)
    seedFeed('c1', [...spokenIn('c1'), l.prompt('r1', 'first'), l.prompt('r2', 'second')])
    draw('c1')
    const atEdge = (edge: 'start' | 'end') =>
      act(() => grabbed.editor!.tf.select(grabbed.editor!.api[edge]([])!))

    await press('ArrowUp')
    expect(markdown()).toBe('second')
    await act(async () =>
      grabbed.editor!.tf.insertText(' plus', { at: grabbed.editor!.api.end([]) }),
    )
    atEdge('start')
    await press('ArrowUp')
    atEdge('end')
    await press('ArrowDown')

    expect(markdown()).toBe('second plus')
  })

  it('keeps taken-back text as a stash when the composer closed before the answer', async () => {
    const answer = heldRetract()
    const l = ledger('c1', 4)
    seedFeed('c1', [...spokenIn('c1'), l.prompt('r1', 'keep me')])
    const view = draw('c1')

    await press('Escape')
    view.unmount()
    await act(async () => answer({ state: 'retracted', text: 'keep me' }))

    expect(loadPromptStashes('w1', 'c1').map((stash) => stash.markdown)).toEqual(['keep me'])
  })

  it('shows the terminal-wait banner only from the chat terminalWait', async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true })
    const submit = submitted()
    const l = ledger('c1', 4)
    seedFeed('c1', spokenIn('c1'))
    const first = draw('c1')
    await type('held')
    await press('Enter')
    await waitFor(() => expect(submit).toHaveBeenCalledTimes(1))
    act(() => seedFeed('c1', [l.prompt(String(submit.mock.calls[0]?.[3]), 'held')]))

    await act(async () => vi.advanceTimersByTime(60_000))
    expect(screen.queryByRole('button', { name: /open terminal/i })).not.toBeInTheDocument()
    expect(screen.queryByText(/only its terminal can give/i)).not.toBeInTheDocument()

    draw('c1', { terminalWaiting: true, terminalWaitKind: '' })
    first.unmount()
    expect(screen.getByText(/only its terminal can give/i)).toBeInTheDocument()
  })
})

describe('AgentChatView composer focus', () => {
  it.each([
    ['takes the keyboard in the focused pane', true],
    ['leaves the keyboard alone in another pane', false],
  ])('%s', (_name, isActivePane) => {
    seedFeed('c1', spokenIn('c1'))
    draw('c1', { isActivePane })

    expect(document.activeElement === box()).toBe(isActivePane)
  })
})

describe('AgentChatView type-to-focus', () => {
  const keys = (...pressed: string[]) => {
    act(() => (document.activeElement as HTMLElement | null)?.blur())
    for (const key of pressed) fireEvent.keyDown(window, { key })
  }

  it('ignores a modifier-held key and leaves the buffer for the plain keys after it', async () => {
    setActiveWorkspaceId('w1')
    seedFeed('c1', spokenIn('c1'))
    draw('c1')
    keys()
    fireEvent.keyDown(window, { key: 'k', metaKey: true })
    keys('h', 'e', 'l', 'l')
    await waitFor(() => expect(markdown()).toBe('hell'))
  })
})

describe('AgentChatView empty document', () => {
  it('greets with no hint rows, and picks another greeting only once reopened', async () => {
    vi.useFakeTimers({ toFake: ['Date'] })
    vi.setSystemTime(new Date(2026, 10, 25, 9))
    const random = vi.spyOn(Math, 'random').mockReturnValue(0.999)
    random.mockReturnValueOnce(0.5).mockReturnValueOnce(0)
    seedFeed('c1', [])
    const view = draw('c1')
    expect(await screen.findByText("Morning. What's first?")).toBeInTheDocument()
    expect(screen.queryByText('Describe the change…')).not.toBeInTheDocument()
    for (const label of ['GOAL', 'WHERE', 'KEEP']) {
      expect(screen.queryByText(label)).not.toBeInTheDocument()
    }

    await type('x', DOCUMENT)
    await act(async () => grabbed.editor!.tf.deleteBackward('character'))
    await act(async () => view.redraw({ isActivePane: false }))
    expect(await screen.findByText("Morning. What's first?")).toBeInTheDocument()

    await act(async () => view.redraw({ visible: false }))
    await act(async () => view.redraw({}))
    expect(await screen.findByText('Who hurt the build?')).toBeInTheDocument()
  })
})

describe('AgentChatView on a phone', () => {
  beforeEach(() => {
    platform.mobile = true
  })

  it('draws the empty document with the phone composer’s metrics', () => {
    seedFeed('c1', [])
    draw('c1')

    const bar = screen.getByTestId('agent-empty-document').querySelector('.dochandle')
    expect(bar).toHaveAttribute('data-touch')
    expect(bar!.querySelector('.grp .selpos')).not.toBeNull()
  })

  it('keeps the view switch beside the model chip while the chat is blank', () => {
    seedFeed('c1', [])
    draw('c1')

    const bar = screen.getByTestId('agent-empty-document').querySelector('.dochandle')
    expect(bar!.querySelector('[role="tablist"]')).not.toBeNull()
    expect(screen.getAllByRole('tablist', { name: 'View' })).toHaveLength(1)
  })

  it('treats Return as a newline: only the send button sends', async () => {
    submitted()
    seedFeed('c1', spokenIn('c1'))
    draw('c1')
    await type('hello')

    await press('Enter')
    expect(screen.queryByTestId('queued-prompt')).not.toBeInTheDocument()

    fireEvent.click(screen.getByRole('button', { name: 'Send prompt' }))
    expect(await screen.findByTestId('queued-prompt')).toHaveTextContent('hello')
  })
})
