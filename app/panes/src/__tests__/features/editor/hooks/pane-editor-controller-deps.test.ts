import type { StoreApi } from 'zustand'
import { describe, expectTypeOf, it } from 'vitest'
import type { PaneEditorControllerDeps } from '@/features/editor/hooks/pane-editor-controller-deps'

describe('PaneEditorControllerDeps', () => {
  it('only needs the readable and subscribable part of the store', () => {
    expectTypeOf<PaneEditorControllerDeps<number>['store']>().toEqualTypeOf<
      Pick<StoreApi<number>, 'getState' | 'subscribe'>
    >()
  })

  it('selects the active buffer from the store state', () => {
    expectTypeOf<PaneEditorControllerDeps<number>['selectActiveBuffer']>().parameter(0).toBeNumber()
  })

  it('returns an unsubscribe from onDidOpen', () => {
    expectTypeOf<PaneEditorControllerDeps<number>['onDidOpen']>().returns.toEqualTypeOf<
      () => void
    >()
  })
})
