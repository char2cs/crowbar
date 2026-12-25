import { act, cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react'
import { afterAll, afterEach, beforeAll, describe, expect, it, vi } from 'vitest'
import { bufferSession } from '@/entries/buffer/buffer-session'
import { documentSession } from '@/entries/buffer/document-session'
import { ShellRichEditor } from '@/entries/buffer/shell-rich-editor'
import { toast } from '@/features/window/stores/notice/toast-store'
import { IS_MAC } from '@/lib/shell/platform'
import { SHELL_BOOTSTRAP_SOURCE } from '@/__tests__/__fixtures__/sdk/shell-bootstrap'

afterEach(() => {
  cleanup()
  documentSession.setState({ text: null })
})

async function shown(text: string) {
  const client = { editDocument: vi.fn(), showSource: vi.fn(), saveDocument: vi.fn() }
  documentSession.setState({ text })
  render(
    <ShellRichEditor
      client={client}
      doc={{ authority: 'host', path: '/r/README.md' }}
      wsId="ws1"
    />,
  )
  await screen.findByText('Hello')
  return client
}

const MOD = { metaKey: IS_MAC, ctrlKey: !IS_MAC }

describe('ShellRichEditor', () => {
  it('takes text the shell sends later while it holds no edits', async () => {
    await shown('# Hello\n')
    act(() => documentSession.setState({ text: '# Again\n' }))
    expect(await screen.findByText('Again')).toBeTruthy()
  })

  it.each([
    [
      'the source view from its toggle',
      'showSource' as const,
      () => {
        fireEvent.click(screen.getByRole('button', { name: 'View markdown source' }))
      },
    ],
    [
      'a save on mod+s',
      'saveDocument' as const,
      () => {
        fireEvent.keyDown(window, { key: 's', ...MOD })
      },
    ],
  ])('asks the shell for %s without writing an untouched document', async (_name, asked, act) => {
    const client = await shown('# Hello\n')
    act()
    expect(client[asked]).toHaveBeenCalledTimes(1)
    expect(client.editDocument).not.toHaveBeenCalled()
  })
})

describe('ShellRichEditor on a locked branch', () => {
  const REASON = 'Read-only: this branch is locked'
  const notice = () => vi.spyOn(toast, 'show')

  afterEach(() => {
    bufferSession.setState({ readOnlyReason: null })
    vi.restoreAllMocks()
  })

  async function locked() {
    bufferSession.setState({ readOnlyReason: REASON })
    const show = notice()
    await shown('# Hello\n')
    return show
  }

  it.each([
    ['a letter', () => fireEvent.keyDown(document.body, { key: 'a' })],
    ['a deletion', () => fireEvent.keyDown(document.body, { key: 'Backspace' })],
    ['a paste', () => fireEvent.paste(document.body)],
  ])('says why when %s changes nothing', async (_name, type) => {
    const show = await locked()

    type()

    expect(show).toHaveBeenCalledExactlyOnceWith(
      expect.objectContaining({ message: REASON, key: 'read-only' }),
    )
  })

  it.each([
    ['a shortcut', () => fireEvent.keyDown(document.body, { key: 'c', ...MOD })],
    ['a caret key', () => fireEvent.keyDown(document.body, { key: 'ArrowDown' })],
    ['a page with the space bar', () => fireEvent.keyDown(document.body, { key: ' ' })],
    [
      'a press on the view switch',
      () =>
        fireEvent.keyDown(screen.getByRole('button', { name: 'View markdown source' }), {
          key: 'Enter',
        }),
    ],
  ])('stays quiet for %s', async (_name, press) => {
    const show = await locked()

    press()

    expect(show).not.toHaveBeenCalled()
  })

  it('stays quiet while the file can be edited', async () => {
    const show = notice()
    await shown('# Hello\n')

    fireEvent.keyDown(document.body, { key: 'a' })

    expect(show).not.toHaveBeenCalled()
  })
})

const ran: string[] = []
const bindings = [
  { keys: 'mod+b', command: 'navigation.toggleSidebar' },
  { keys: 'mod+/', command: 'panes.toggleEditor' },
  { keys: 'mod+s', command: 'a.command.on.the.save.chord' },
  { keys: 'mod+alt+n', command: 'agent.newChatTerminal' },
  { keys: 'mod+t', command: 'tabs.new' },
  { keys: 'mod+shift+1', command: 'navigation.selectProject.1' },
  { keys: 'mod+!', command: 'bound.to.a.shifted.digit' },
  { keys: 'mod+}', command: 'bound.to.a.shifted.bracket' },
]

class NotFoundRequest {
  status = 404
  open() {}
  send() {}
}

function recordCommands(text: string) {
  const frame = JSON.parse(text.slice(text.indexOf(':') + 1))
  if (frame.kind === 'command.run') ran.push(frame.command)
}

function insideContentEditable(this: HTMLElement) {
  return this.closest('[contenteditable="true"]') !== null
}

function stubEditableDom() {
  Object.defineProperty(HTMLElement.prototype, 'isContentEditable', {
    get: insideContentEditable,
    configurable: true,
  })
  Object.defineProperty(navigator, 'platform', {
    value: IS_MAC ? 'MacIntel' : 'Linux x86_64',
    configurable: true,
  })
}

function bootstrapShell() {
  vi.stubGlobal('XMLHttpRequest', NotFoundRequest)
  Object.assign(window, { __CROWBAR__: { api: '' }, ipc: { postMessage: recordCommands } })
  new Function(SHELL_BOOTSTRAP_SOURCE)()
  const receive = (window as unknown as { __crowbarReceive: (text: string) => void })
    .__crowbarReceive
  receive(JSON.stringify({ kind: 'keybindings', bindings }))
  vi.unstubAllGlobals()
}

describe('ShellRichEditor in a page the shell bootstrapped', () => {
  afterAll(() => {
    Reflect.deleteProperty(HTMLElement.prototype, 'isContentEditable')
  })

  beforeAll(() => {
    stubEditableDom()
    bootstrapShell()
  })

  afterEach(() => {
    ran.length = 0
  })

  function focused() {
    const editable = document.querySelector<HTMLElement>('[data-slate-editor]')!
    editable.tabIndex = 0
    editable.focus()
    return editable
  }

  async function selected(text: string) {
    const editable = focused()
    const leaf = screen.getByText(text).firstChild!
    vi.useFakeTimers()
    await act(async () => {
      document.getSelection()?.setBaseAndExtent(leaf, 0, leaf, text.length)
      document.dispatchEvent(new Event('selectionchange'))
      await vi.advanceTimersByTimeAsync(200)
    })
    vi.useRealTimers()
    return editable
  }

  it('bolds on mod+b and leaves the sidebar alone', async () => {
    const client = await shown('Hello\n')
    const editable = await selected('Hello')

    fireEvent.keyDown(editable, { key: 'b', code: 'KeyB', ...MOD })

    await waitFor(() =>
      expect(client.editDocument).toHaveBeenLastCalledWith(expect.stringContaining('**Hello**'), 0),
    )
    expect(ran).toEqual([])
  })

  it('runs an app shortcut the editor does not use', async () => {
    await shown('Hello\n')

    fireEvent.keyDown(focused(), { key: '/', code: 'Slash', ...MOD })

    expect(ran).toEqual(['panes.toggleEditor'])
  })

  it('leaves a bound chord with the element that handled it', async () => {
    await shown('Hello\n')
    const editable = focused()
    editable.addEventListener('keydown', (event) => event.preventDefault(), { once: true })

    fireEvent.keyDown(editable, { key: '/', code: 'Slash', ...MOD })

    expect(ran).toEqual([])
  })

  it('yields to a handler the page put on the window after the bootstrap', async () => {
    const client = await shown('# Hello\n')

    fireEvent.keyDown(window, { key: 's', code: 'KeyS', ...MOD })

    expect(client.saveDocument).toHaveBeenCalledTimes(1)
    expect(ran).toEqual([])
  })

  it.each([
    ['!', 'Digit1', ['bound.to.a.shifted.digit']],
    ['}', 'BracketRight', ['bound.to.a.shifted.bracket']],
    ['/', 'Digit7', ['panes.toggleEditor']],
    ['T', 'KeyT', []],
  ])('runs what the shell recorded for shift typing %s', async (key, code, commands) => {
    await shown('# Hello\n')

    fireEvent.keyDown(document.body, { key, code, shiftKey: true, ...MOD })

    expect(ran).toEqual(commands)
  })

  it.each(['˜', 'Dead'])('names a chord by its key position when it composes %s', async (key) => {
    await shown('# Hello\n')

    fireEvent.keyDown(document.body, { key, code: 'KeyN', altKey: true, ...MOD })

    expect(ran).toEqual(['agent.newChatTerminal'])
  })
})
