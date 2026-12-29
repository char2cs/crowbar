import { act, fireEvent, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, beforeEach, describe, expect, it, vi, type MockInstance } from 'vitest'
import { delta, ledger, seedFeed, spokenIn } from '@/__tests__/__fixtures__/transcript/ledger-rows'
import * as commands from '@/features/agent/api/chat/agent-chat-commands'
import * as uploadApi from '@/features/agent/api/upload/upload-chat-attachment'
import { deliverShellFileDrop } from '@/features/file-system/tauri-file-drop'
import { useDraftSendingStore } from '@/features/agent/lib/chat/draft-chat'
import {
  loadPromptStashes,
  stashPrompt,
} from '@/features/agent/composer/draft/stash/prompt-stash-persistence'
import { promptStashRegistry } from '@/features/agent/stores/prompt/prompt-stash-registry'
import { writeDraft } from '@/features/agent/composer/draft/persist/draft-persistence'
import * as reads from '@/features/agent/api/chat/agent-chat-reads'
import type { AgentTelemetry } from '@/features/agent/api/usage/agent-telemetry'
import * as serialization from '@/features/agent/composer/plate/shape/chat-composer-serialization'
import * as transcriptModule from '@/features/agent/transcript/agent-transcript'
import { chatStore } from '@/features/agent/stores/chat-store'
import { entityStore } from '@/core/entities/entity/entity-store'
import { applyFeedFrame, failFeed } from '@/features/agent/stores/feed/feed-folds'
import { provider, slashCatalog } from '@/__tests__/__fixtures__/chat/agent-chat'
import {
  drawRunningWithStashes,
  holdStashes,
  openStashes,
  pickFromAddMenu,
  stashEntry,
  stashPicker,
} from '@/__tests__/__fixtures__/composer/stash-picker'
import {
  box,
  COMPOSER,
  drawChatView as draw,
  focusBox,
  grabbed,
  markdown,
  plainSend,
  press,
  submitted,
  type,
} from '@/__tests__/__fixtures__/chat/agent-chat-view'

const platform = vi.hoisted(() => ({ mobile: false }))
vi.mock('@/lib/shell/platform', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@/lib/shell/platform')>()),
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
  vi.spyOn(document, 'hasFocus').mockReturnValue(true)
})

afterEach(() => {
  platform.mobile = false
  HTMLElement.prototype.getBoundingClientRect = originalRect
  vi.restoreAllMocks()
  vi.useRealTimers()
})

const DOCUMENT = /describe the change/i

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
    const requestId = String(submit.mock.calls[0]?.[0].clientRequestId)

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

    await waitFor(() => expect(submit).toHaveBeenCalledWith(plainSend('/compact')))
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
    const requestId = String(submit.mock.calls[0]?.[0].clientRequestId)
    act(() => seedFeed('c1', [l.prompt(requestId, long), l.start('turn-1', requestId)]))
    act(() => seedFeed('c1', [l.text('turn-1', 'm1', 0, '1\n2\n3', true), l.end('turn-1')]))

    expect(submit.mock.calls[0]?.[0].text).toBe(`# ${long}`)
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
    expect(submit.mock.calls[0]?.[0].text).toBe('ship snake_case_file.py')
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
    await waitFor(() => expect(submit).toHaveBeenCalledWith(plainSend('# add a flag')))
    expect(screen.getAllByRole('textbox')).toEqual([box()])
    expect(box()).toBe(editable)
    expect(markdown()).toBe('')
  })

  it.each([{ metaKey: true }, { ctrlKey: true }])(
    'keeps a long draft when Save (%o) is pressed out of habit',
    async (modifier) => {
      seedFeed('c1', [])
      draw('c1')

      await type('a long draft I must not lose', DOCUMENT)
      await press('s', DOCUMENT, modifier)

      expect(markdown()).toContain('a long draft I must not lose')
      expect(loadPromptStashes('w1', 'c1')).toEqual([])
    },
  )

  it('restores a stashed prompt from the + menu, and only offers it when there is one', async () => {
    const user = userEvent.setup()
    seedFeed('c1', [])
    const view = draw('c1')
    await user.click(screen.getByRole('button', { name: /add to this message/i }))
    await screen.findByRole('menuitem', { name: /run a command/i })
    expect(screen.queryByRole('menuitem', { name: /restore stash/i })).toBeNull()
    await user.keyboard('{Escape}')
    view.unmount()

    stashPrompt(promptStashRegistry, 'w1', 'c1', 'a stashed prompt')
    draw('c1')
    await user.click(screen.getByRole('button', { name: /add to this message/i }))
    await user.click(await screen.findByRole('menuitem', { name: /restore stash/i }))

    await waitFor(() => expect(markdown()).toContain('a stashed prompt'))
    expect(loadPromptStashes('w1', 'c1')).toEqual([])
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
    expect(upload).toHaveBeenCalledWith({
      wsId: 'w1',
      chatId: 'c1',
      input: { path: '/Users/me/c.txt' },
    })
    await waitFor(() => expect(markdown()).toContain('[c.txt](chats/c1/attachments/z-c.txt)'))
  })
})

describe('AgentChatView Esc', () => {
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

  it('shows the terminal-wait banner only from the chat terminalWait', async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true })
    const submit = submitted()
    const l = ledger('c1', 4)
    seedFeed('c1', spokenIn('c1'))
    const first = draw('c1')
    await type('held')
    await press('Enter')
    await waitFor(() => expect(submit).toHaveBeenCalledTimes(1))
    act(() => seedFeed('c1', [l.prompt(String(submit.mock.calls[0]?.[0].clientRequestId), 'held')]))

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

describe('AgentChatView typing with nothing focused', () => {
  it('lands a plain key in the composer and hands it the keyboard, leaving a chord with the shell', async () => {
    seedFeed('c1', spokenIn('c1'))
    draw('c1')
    act(() => (document.activeElement as HTMLElement | null)?.blur())
    fireEvent.keyDown(document.body, { key: 'k', metaKey: true })
    fireEvent.keyDown(document.body, { key: 'h' })
    await waitFor(() => expect(markdown()).toBe('h'))
    expect(box()).toHaveFocus()
  })

  it('takes no keys while the chat is behind its terminal', () => {
    seedFeed('c1', spokenIn('c1'))
    draw('c1', { active: false })
    act(() => (document.activeElement as HTMLElement | null)?.blur())
    fireEvent.keyDown(document.body, { key: 'h' })
    expect(markdown()).toBe('')
  })
})

describe('AgentChatView stashed prompts while a turn runs', () => {
  it('restores the only stash into the message, which keeps the keyboard', async () => {
    await drawRunningWithStashes('one')

    await openStashes()

    expect(stashPicker()).toBeNull()
    expect(markdown()).toBe('one')
    expect(box()).toHaveFocus()
  })

  it.each([/mention a file/i, /run a command/i])('keeps the keyboard after %s', async (name) => {
    await drawRunningWithStashes()
    await pickFromAddMenu(name)
    expect(box()).toHaveFocus()
  })

  it('hands the keyboard back to the message when Escape closes the picker', async () => {
    await drawRunningWithStashes('one', 'two')
    await openStashes()
    expect(stashEntry(/one/)).toHaveFocus()

    await act(async () => void fireEvent.keyDown(stashEntry(/one/), { key: 'Escape' }))

    expect(stashPicker()).toBeNull()
    expect(box()).toHaveFocus()
  })

  it('keeps the keyboard in the picker when the entry holding it is delivered', async () => {
    await drawRunningWithStashes('queued', 'mine')
    await openStashes()

    await act(async () => void holdStashes('mine'))

    expect(stashEntry(/mine/)).toHaveFocus()
  })

  it('closes on the message once every entry has left', async () => {
    await drawRunningWithStashes('queued', 'mine')
    await openStashes()

    await act(async () => void holdStashes())

    expect(stashPicker()).toBeNull()
    expect(box()).toHaveFocus()
  })

  it('hands the keyboard back when the draft changing closes the picker', async () => {
    await drawRunningWithStashes('one', 'two')
    await openStashes()

    await act(async () => grabbed.editor!.tf.insertText('typed'))

    expect(stashPicker()).toBeNull()
    expect(box()).toHaveFocus()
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

describe('AgentChatView model name', () => {
  const selectable = [
    provider('provider-b', 'Provider B', { modelSelect: true, models: ['model-five'] }),
  ]

  it('names the launch model on the blank document handle too', () => {
    seedFeed('c1', [])
    draw('c1', { providers: selectable, launchModel: 'model-luna' })

    expect(screen.getByTestId('agent-selection-picker')).toHaveAccessibleName(
      'Agent: Provider B, model model-luna, effort Default',
    )
  })

  it('keeps the reported display name when a live runner reports its raw launch id', () => {
    const report: AgentTelemetry = {
      observedAt: '2026-09-23T00:00:00Z',
      source: 'callback',
      model: { id: 'model-x-4-5', displayName: 'Model X 4.5' },
    }
    entityStore.setState((s) => ({
      byKind: { ...s.byKind, telemetry: { ...s.byKind.telemetry, c1: { v: 1, data: report } } },
    }))
    seedFeed('c1', spokenIn('c1'))
    draw('c1', { providers: selectable, launchModel: 'model-x-4-5' })

    const picker = screen.getByTestId('agent-selection-picker')
    expect(picker).toHaveTextContent('Model X 4.5')
    expect(picker).toHaveAccessibleName('Agent: Provider B, model Model X 4.5, effort Default')
  })
})
