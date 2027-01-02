import { act, createRef } from 'react'
import { fireEvent, render, screen } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { AgentComposer } from '@/features/agent/composer/agent-composer'
import type { ChatMarkdownEditorHandle } from '@/features/agent/composer/plate/editor/chat-markdown-editor-handle'

type AgentComposerProps = Parameters<typeof AgentComposer>[0]

function draw(overrides: Partial<AgentComposerProps> = {}) {
  const editorRef = createRef<ChatMarkdownEditorHandle>()
  const props: AgentComposerProps = {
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
    ...overrides,
  }
  const result = render(<AgentComposer {...props} />)
  return {
    markdown: () => editorRef.current?.getMarkdown() ?? '',
    load: (text: string) => act(async () => editorRef.current?.setMarkdown(text)),
    rerenderWith: (more: Partial<AgentComposerProps>) =>
      result.rerender(<AgentComposer {...props} {...more} />),
    unmount: result.unmount,
  }
}

beforeEach(() => localStorage.clear())

describe('the chat pane keyboard target', () => {
  const box = () => screen.getByRole('textbox', { name: 'Message the agent' })
  const pageActivation = (value: { hasBeenActive: boolean }) =>
    Object.defineProperty(navigator, 'userActivation', { value, configurable: true })
  const settled = () => act(() => vi.runAllTimersAsync())

  const pageHoldsKeys = () => vi.spyOn(document, 'hasFocus').mockReturnValue(true)
  const shellHoldsKeys = () => vi.spyOn(document, 'hasFocus').mockReturnValue(false)

  beforeEach(() => {
    vi.useFakeTimers()
    pageHoldsKeys()
  })
  afterEach(() => {
    vi.useRealTimers()
    vi.restoreAllMocks()
    Reflect.deleteProperty(navigator, 'userActivation')
  })

  const nothingFocused = () => act(() => (document.activeElement as HTMLElement | null)?.blur())

  it.each([
    ['in a page never pressed before', false],
    ['in a page already pressed, as after a switch from the sidebar', true],
  ])('takes it when its pane gains focus, %s', async (_name, hasBeenActive) => {
    pageActivation({ hasBeenActive })
    const { rerenderWith } = draw({ focused: false })
    await settled()
    expect(box()).not.toHaveFocus()

    rerenderWith({ focused: true })
    await settled()

    expect(box()).toHaveFocus()
  })

  it('takes it again every time its pane gains focus, not only the first', async () => {
    const view = draw({ focused: true })
    await view.load('[chip.png](att://a)')
    await settled()
    view.rerenderWith({ focused: false })
    await settled()
    nothingFocused()
    expect(box()).not.toHaveFocus()

    view.rerenderWith({ focused: true })
    await settled()

    expect(box()).toHaveFocus()
  })

  it('waits while the shell holds the keys, and takes them when the shell hands them over', async () => {
    const view = draw({ focused: false })
    await view.load('draft')
    await settled()
    nothingFocused()
    shellHoldsKeys()

    view.rerenderWith({ focused: true })
    await settled()
    expect(box()).not.toHaveFocus()

    pageHoldsKeys()
    act(() => void window.dispatchEvent(new FocusEvent('focus')))

    expect(box()).toHaveFocus()
  })

  const caretOffset = () => document.getSelection()!.anchorOffset
  const caretAt = (offset: number) => {
    const text = box().querySelector('[data-slate-string]')!.firstChild!
    act(() => void document.getSelection()!.collapse(text, offset))
  }
  const keysComeBack = () => {
    pageHoldsKeys()
    act(() => void window.dispatchEvent(new FocusEvent('focus')))
  }

  it('puts the caret at the end of the draft when the shell hands back keys its composer kept', async () => {
    const view = draw()
    await view.load('draft')
    await settled()
    caretAt(2)
    shellHoldsKeys()

    keysComeBack()

    expect(box()).toHaveFocus()
    expect(caretOffset()).toBe(5)
  })

  it('keeps the caret a press placed while the shell held the keys', async () => {
    const view = draw()
    await view.load('draft')
    await settled()
    shellHoldsKeys()
    fireEvent.pointerDown(box())
    caretAt(2)

    keysComeBack()

    expect(caretOffset()).toBe(2)
  })

  it('gives the composer the keys back after a click on blank transcript space', async () => {
    const view = draw()
    await view.load('draft')
    await settled()
    const transcript = document.body.appendChild(document.createElement('p'))
    nothingFocused()
    let caretAtFocus = -1
    document.addEventListener('focusin', () => (caretAtFocus = caretOffset()), { once: true })

    fireEvent.click(transcript)

    expect(box()).toHaveFocus()
    expect(caretAtFocus).toBe(5)
    transcript.remove()
  })

  it('leaves a selection made by a click in the transcript copyable', async () => {
    draw()
    const words = document.body.appendChild(document.createElement('p'))
    words.textContent = 'copy these words'
    nothingFocused()
    document.getSelection()!.selectAllChildren(words)

    fireEvent.click(words)

    expect(box()).not.toHaveFocus()
    expect(document.getSelection()!.toString()).toBe('copy these words')
    words.remove()
  })

  it('takes the keyboard after the draft it restores as it mounts', async () => {
    const before = draw({ focused: false })
    await before.load('kept draft')
    await settled()
    before.unmount()
    let atFocus: [string | null | undefined, number] | null = null
    const takeCaret = () => {
      const caret = document.getSelection()!
      atFocus = [caret.anchorNode?.textContent, caret.anchorOffset]
    }
    document.addEventListener('focusin', takeCaret, { once: true })

    draw({ focused: true })
    await settled()

    expect(box()).toHaveFocus()
    expect(atFocus).toEqual(['kept draft', 10])
  })

  it('takes nothing when the keys come back to a page whose pane is not focused', async () => {
    draw({ focused: false })
    nothingFocused()

    act(() => void window.dispatchEvent(new FocusEvent('focus')))

    expect(box()).not.toHaveFocus()
  })

  it('leaves a field that already holds the keyboard alone', async () => {
    const { rerenderWith } = draw({ focused: false })
    const field = document.body.appendChild(document.createElement('input'))
    field.focus()

    rerenderWith({ focused: true })
    await settled()

    expect(field).toHaveFocus()
    field.remove()
  })

  it('leaves a selection in the transcript copyable', async () => {
    const { rerenderWith } = draw({ focused: false })
    const words = document.body.appendChild(document.createElement('p'))
    words.textContent = 'copy these words'
    nothingFocused()
    document.getSelection()!.selectAllChildren(words)

    rerenderWith({ focused: true })
    await settled()

    expect(box()).not.toHaveFocus()
    expect(document.getSelection()!.toString()).toBe('copy these words')
    words.remove()
  })

  it('takes a printable key that lands on nothing, after what it already holds', async () => {
    const view = draw()
    await view.load('draft')
    nothingFocused()

    const kept = fireEvent.keyDown(document.body, { key: 'x' })

    expect(kept).toBe(false)
    expect(view.markdown()).toBe('draftx')
    expect(box()).toHaveFocus()
  })

  it('types each key once, with no replay, however fast they come', async () => {
    const view = draw()
    for (const key of ['L', '1']) {
      nothingFocused()
      fireEvent.keyDown(document.body, { key })
    }
    for (const key of ['L', '2']) fireEvent.keyDown(box(), { key })

    expect(view.markdown()).toBe('L1')
  })

  it('takes the keyboard for a paste that lands on nothing, and lets the paste through', async () => {
    draw()
    nothingFocused()

    const kept = fireEvent.keyDown(document.body, { key: 'v', metaKey: true })

    expect(kept).toBe(true)
    expect(box()).toHaveFocus()
  })

  it.each([
    ['a shell chord', { key: 'k', metaKey: true }],
    ['an option chord', { key: 'k', altKey: true }],
    ['a copy', { key: 'c', metaKey: true }],
  ])('leaves %s with the shell', async (_name, key) => {
    const view = draw()
    nothingFocused()

    fireEvent.keyDown(document.body, key)

    expect(box()).not.toHaveFocus()
    expect(view.markdown()).toBe('')
  })

  it('leaves a key on a focused control to that control', async () => {
    const view = draw()
    const control = document.body.appendChild(document.createElement('button'))
    control.focus()

    fireEvent.keyDown(control, { key: ' ' })

    expect(control).toHaveFocus()
    expect(view.markdown()).toBe('')
    control.remove()
  })

  it('takes no keys while its pane is not focused', async () => {
    const view = draw({ focused: false })
    nothingFocused()

    fireEvent.keyDown(document.body, { key: 'x' })

    expect(view.markdown()).toBe('')
  })

  it.each([
    [true, true],
    [false, false],
  ])('takes typing back from an answered wait, focused %s', async (focused, taken) => {
    const { rerenderWith } = draw({ focused, terminalWait: { kind: 'workspace_trust' } })
    act(() => (document.activeElement as HTMLElement).blur())
    await settled()

    rerenderWith({ terminalWait: undefined })
    await settled()

    expect(document.activeElement === box()).toBe(taken)
  })
})
