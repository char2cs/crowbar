import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

const scheduled: (() => void)[] = []
vi.mock('@/features/editor/lib/selection/idle-task', () => ({
  scheduleIdleTask: (task: () => void) => {
    scheduled.push(task)
    return { cancel: () => {} }
  },
}))
const editorPaneLoaded = vi.hoisted(() => vi.fn())
vi.mock('@/features/panes/components/editor/editor-pane', () => {
  editorPaneLoaded()
  return { EditorPane: () => null }
})

import { prefetchEditorChunks } from '@/features/panes/components/editor/prefetch-editor-chunks'

beforeEach(() => {
  scheduled.length = 0
  editorPaneLoaded.mockClear()
})
afterEach(() => vi.restoreAllMocks())

describe('prefetchEditorChunks', () => {
  it('only schedules the load; nothing is fetched on the calling path', () => {
    prefetchEditorChunks()
    expect(scheduled).toHaveLength(1)
    expect(editorPaneLoaded).not.toHaveBeenCalled()
  })

  it('fetches the editor pane chunk when the idle slot arrives', async () => {
    prefetchEditorChunks()
    scheduled[0]()
    await vi.waitFor(() => expect(editorPaneLoaded).toHaveBeenCalledTimes(1))
  })
})
