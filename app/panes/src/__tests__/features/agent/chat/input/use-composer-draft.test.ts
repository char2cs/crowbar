import { act, renderHook } from '@testing-library/react'
import { beforeEach, describe, expect, it } from 'vitest'
import { promptStashRegistry } from '@/features/agent/stores/prompt/prompt-stash-registry'
import { useComposerDraft } from '@/features/agent/chat/input/use-composer-draft'
import {
  loadPromptStashes,
  stashPrompt,
} from '@/features/agent/composer/draft/stash/prompt-stash-persistence'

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
