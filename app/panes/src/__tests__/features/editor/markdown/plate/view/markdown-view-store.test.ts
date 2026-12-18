import { beforeEach, describe, expect, it } from 'vitest'
import {
  useMarkdownViewStore,
  selectMarkdownView,
} from '@/features/editor/markdown/plate/view/markdown-view-store'

describe('markdown view store', () => {
  beforeEach(() => useMarkdownViewStore.setState({ views: {} }))

  it('defaults to rich for an unknown buffer', () => {
    expect(selectMarkdownView('b1')(useMarkdownViewStore.getState())).toBe('rich')
  })

  it.each(['source', 'rich'] as const)('setView records the %s mode', (mode) => {
    useMarkdownViewStore.getState().setView('b1', mode)
    expect(selectMarkdownView('b1')(useMarkdownViewStore.getState())).toBe(mode)
  })

  it('toggleView flips rich<->source from the default', () => {
    useMarkdownViewStore.getState().toggleView('b1')
    expect(selectMarkdownView('b1')(useMarkdownViewStore.getState())).toBe('source')
    useMarkdownViewStore.getState().toggleView('b1')
    expect(selectMarkdownView('b1')(useMarkdownViewStore.getState())).toBe('rich')
  })

  it('clearView removes the entry', () => {
    useMarkdownViewStore.getState().setView('b1', 'source')
    useMarkdownViewStore.getState().clearView('b1')
    expect(useMarkdownViewStore.getState().views.b1).toBeUndefined()
  })
})
