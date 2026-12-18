import { describe, expectTypeOf, it } from 'vitest'
import type { IModelLike } from '@/features/editor/documents/model/i-model-like'

describe('IModelLike', () => {
  it('exposes a read-only uri and text accessors', () => {
    expectTypeOf<IModelLike['uri']>().toBeString()
    expectTypeOf<IModelLike['getValue']>().returns.toBeString()
    expectTypeOf<IModelLike['getValueLength']>().returns.toBeNumber()
  })

  it('returns a disposable from the change subscription', () => {
    expectTypeOf<IModelLike['onDidChangeContent']>().returns.toEqualTypeOf<{
      dispose(): void
    }>()
  })
})
