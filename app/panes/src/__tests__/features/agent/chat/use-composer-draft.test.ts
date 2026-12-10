import { act, renderHook } from '@testing-library/react'
import { beforeEach, describe, expect, it } from 'vitest'
import { useComposerDraft } from '@/features/agent/chat/use-composer-draft'
import {
  loadPromptStashes,
  stashPrompt,
} from '@/features/agent/composer/lib/prompt-stash-persistence'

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
  it('restores a lone stash straight away and leaves the store empty', () => {
    stashPrompt('w1', 'c1', 'the failed prompt')
    const { result } = renderComposer()

    act(() => result.current.openStashes())

    expect(result.current.stashPickerOpen).toBe(false)
    expect(stored()).toEqual([])
  })

  it('opens the picker when there are several, changing nothing until one is chosen', () => {
    stashPrompt('w1', 'c1', 'older')
    stashPrompt('w1', 'c1', 'newer')
    const { result } = renderComposer()

    act(() => result.current.openStashes())

    expect(result.current.stashPickerOpen).toBe(true)
    expect(stored()).toEqual(['newer', 'older'])
  })

  it('keeps a stash added meanwhile when restoring another', () => {
    stashPrompt('w1', 'c1', 'older')
    const { result } = renderComposer()
    const older = result.current.stashes[0]

    act(() => {
      stashPrompt('w1', 'c1', 'the failed prompt')
    })
    act(() => result.current.restoreStash(older))

    expect(stored()).toEqual(['the failed prompt'])
  })
})
