import { act, renderHook } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { promptStashRegistry } from '@/features/agent/stores/prompt/prompt-stash-registry'
import { useComposerDraft } from '@/features/agent/chat/input/use-composer-draft'
import {
  loadPromptStashes,
  savePromptStashes,
  stashPrompt,
} from '@/features/agent/composer/draft/stash/prompt-stash-persistence'
import type { ChatMarkdownEditorHandle } from '@/features/agent/composer/plate/editor/chat-markdown-editor-handle'

const stored = () => loadPromptStashes('w1', 'c1').map((stash) => stash.markdown)

function renderComposer() {
  return renderHook(() =>
    useComposerDraft({
      wsId: 'w1',
      chatId: 'c1',
      providerId: 'claude',
      catalogActive: false,
      history: { reset: () => {} },
    }),
  )
}

beforeEach(() => localStorage.clear())

describe('useComposerDraft — stashed prompts', () => {
  it.each([
    { name: 'restores a lone stash straight away', held: ['the only one'], open: false, kept: [] },
    {
      name: 'opens the picker over several, changing nothing until one is chosen',
      held: ['older', 'newer'],
      open: true,
      kept: ['newer', 'older'],
    },
  ])('$name', ({ held, open, kept }) => {
    for (const words of held) stashPrompt(promptStashRegistry, 'w1', 'c1', words)
    const { result } = renderComposer()

    act(() => result.current.openStashes())

    expect(result.current.stashPickerOpen).toBe(open)
    expect(stored()).toEqual(kept)
  })

  it('keeps a stash added meanwhile when restoring another', () => {
    stashPrompt(promptStashRegistry, 'w1', 'c1', 'older')
    const { result } = renderComposer()
    const older = result.current.stashes[0]

    act(() => {
      stashPrompt(promptStashRegistry, 'w1', 'c1', 'the failed prompt')
    })
    const listed = result.current.stashes.map((stash) => stash.markdown)
    expect(listed).toEqual(['the failed prompt', 'older'])
    act(() => result.current.restoreStash(older))

    expect(stored()).toEqual(['the failed prompt'])
  })
})

function fakeEditor(typed: string): Partial<ChatMarkdownEditorHandle> {
  const chunks = [typed]
  return {
    getMarkdown: () => chunks.join('\n\n'),
    setMarkdown: (next) => void chunks.splice(0, chunks.length, next),
    appendMarkdown: (next) => void chunks.push(next),
    focus: vi.fn(),
  }
}

function composing(typed: string) {
  const rendered = renderComposer()
  const handle = fakeEditor(typed)
  rendered.result.current.editorRef.current = handle as ChatMarkdownEditorHandle
  return { ...rendered, shown: () => handle.getMarkdown?.(), focus: handle.focus }
}

describe('useComposerDraft — taking a prompt in to edit', () => {
  it.each([
    { name: 'an empty composer takes it and stashes nothing', typed: '', kept: [] },
    { name: 'text already typed moves to the stash', typed: 'half typed', kept: ['half typed'] },
  ])('$name', ({ typed, kept }) => {
    const { result, shown, focus } = composing(typed)

    act(() => result.current.editInstead('the queued one'))

    expect(shown()).toBe('the queued one')
    expect(focus).toHaveBeenCalled()
    expect(stored()).toEqual(kept)
  })

  it('keeps both in the composer when the typed text cannot be stashed', () => {
    const long = 'x'.repeat(70 * 1024)
    const { result, shown, focus } = composing(long)

    act(() => result.current.editInstead('the queued one'))

    expect(shown()).toBe(`${long}\n\nthe queued one`)
    expect(focus).toHaveBeenCalled()
  })
})

describe('useComposerDraft — a message an older build left in the stash', () => {
  it('is listed and restored like any other, once', () => {
    const left = { id: 'unsent:r1', markdown: 'never sent', createdAt: '2026-01-02T03:04:05Z' }
    savePromptStashes(promptStashRegistry, 'w1', 'c1', [left])
    const { result, shown } = composing('')
    expect(result.current.stashes.map((stash) => stash.markdown)).toEqual(['never sent'])

    act(() => result.current.openStashes())

    expect(shown()).toBe('never sent')
    expect(stored()).toEqual([])
  })
})

describe('useComposerDraft — another thread', () => {
  it('types the @ for the person and offers threads alone', () => {
    const { result } = composing('')
    const insertTrigger = vi.fn()
    result.current.editorRef.current!.insertTrigger = insertTrigger

    act(() => result.current.mentionThread())

    expect(insertTrigger).toHaveBeenCalledExactlyOnceWith('@')
    expect(result.current.mention.threadsOnly).toBe(true)
  })
})
