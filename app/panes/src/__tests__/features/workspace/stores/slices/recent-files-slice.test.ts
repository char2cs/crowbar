import { describe, it, expect, beforeEach } from 'vitest'
import { createStore } from 'zustand'
import { immer } from 'zustand/middleware/immer'
import {
  createRecentFilesSlice,
  type RecentFilesSlice,
} from '@/features/workspace/stores/slices/recent-files-slice'

function makeStore() {
  return createStore<RecentFilesSlice>()(
    immer((set, get) =>
      createRecentFilesSlice(
        ...([set, get, {}] as unknown as Parameters<typeof createRecentFilesSlice>),
      ),
    ),
  )
}

type Actions = ReturnType<ReturnType<typeof makeStore>['getState']>['recentFilesActions']

describe('recent-files-slice', () => {
  let store: ReturnType<typeof makeStore>
  beforeEach(() => {
    store = makeStore()
  })

  it('starts with no recent files', () => {
    expect(store.getState().recentFilesActions.getRecentFiles()).toHaveLength(0)
  })

  it('addRecentFile adds an entry', () => {
    store.getState().recentFilesActions.addRecentFile('/src/index.ts', 'index.ts')
    const files = store.getState().recentFilesActions.getRecentFiles()
    expect(files).toHaveLength(1)
    expect(files[0].path).toBe('/src/index.ts')
    expect(files[0].name).toBe('index.ts')
  })

  it('addRecentFile moves existing entry to front', () => {
    const actions = store.getState().recentFilesActions
    actions.addRecentFile('/a.ts', 'a.ts')
    actions.addRecentFile('/b.ts', 'b.ts')
    actions.addRecentFile('/a.ts', 'a.ts')
    const files = actions.getRecentFiles()
    expect(files).toHaveLength(2)
    expect(files[0].path).toBe('/a.ts')
  })

  it('caps at 50 entries', () => {
    const actions = store.getState().recentFilesActions
    for (let i = 0; i < 60; i++) {
      actions.addRecentFile(`/file${i}.ts`, `file${i}.ts`)
    }
    expect(actions.getRecentFiles()).toHaveLength(50)
  })

  it.each([
    ['removeRecentFile removes the entry', (a: Actions) => a.removeRecentFile('/a.ts')],
    ['clearRecentFiles empties the list', (a: Actions) => a.clearRecentFiles()],
  ])('%s', (_name, act) => {
    const actions = store.getState().recentFilesActions
    actions.addRecentFile('/a.ts', 'a.ts')
    act(actions)
    expect(actions.getRecentFiles()).toHaveLength(0)
  })
})
