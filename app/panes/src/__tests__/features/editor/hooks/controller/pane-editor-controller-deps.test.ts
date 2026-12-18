import type { StoreApi } from 'zustand'
import { describe, expectTypeOf, it } from 'vitest'
import type { PaneEditorControllerDeps } from '@/features/editor/hooks/controller/pane-editor-controller-deps'

describe('PaneEditorControllerDeps', () => {
  it('needs only the readable, subscribable store and returns an unsubscribe from onDidOpen', () => {
    type Deps = PaneEditorControllerDeps<number>
    expectTypeOf<Deps['store']>().toEqualTypeOf<Pick<StoreApi<number>, 'getState' | 'subscribe'>>()
    expectTypeOf<Deps['selectActiveBuffer']>().parameter(0).toBeNumber()
    expectTypeOf<Deps['onDidOpen']>().returns.toEqualTypeOf<() => void>()
  })
})
