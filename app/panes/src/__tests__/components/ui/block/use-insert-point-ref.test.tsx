import { renderHook } from '@testing-library/react'
import { createPlateEditor, Plate } from 'platejs/react'
import type { PlateEditor } from 'platejs/react'
import type { ReactNode } from 'react'
import { describe, expect, it } from 'vitest'
import { useInsertPointRef } from '@/components/ui/block/use-insert-point-ref'

function setup(index: number) {
  const editor: PlateEditor = createPlateEditor({
    value: [
      { type: 'p', children: [{ text: 'first' }] },
      { type: 'p', children: [{ text: 'second' }] },
    ],
  })
  const wrapper = ({ children }: { children: ReactNode }) => (
    <Plate editor={editor}>{children}</Plate>
  )
  const element = editor.children[index] as never

  return { editor, hook: renderHook(() => useInsertPointRef(element), { wrapper }) }
}

describe('useInsertPointRef', () => {
  it.each([
    [1, { offset: 5, path: [0, 0] }],
    [0, undefined],
  ])('for element %i tracks the point %o before it', (index, point) => {
    const { hook } = setup(index)

    expect(hook.result.current.current?.current ?? undefined).toEqual(point)
  })

  it('follows the point when text is inserted before it', () => {
    const { editor, hook } = setup(1)

    editor.tf.insertText('x', { at: { offset: 0, path: [0, 0] } })

    expect(hook.result.current.current?.current).toEqual({ offset: 6, path: [0, 0] })
  })

  it('releases the point on unmount', () => {
    const { hook } = setup(1)

    hook.unmount()

    expect(hook.result.current.current).toBeNull()
  })
})
