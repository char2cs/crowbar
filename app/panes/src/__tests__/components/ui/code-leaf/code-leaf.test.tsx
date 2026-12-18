import { act, cleanup, render } from '@testing-library/react'
import { afterEach, describe, expect, it } from 'vitest'
import { createPlateEditor, Plate, PlateContent } from 'platejs/react'
import { BasicMarksKit } from '@/components/editor/plugins/basic/basic-marks-kit'

afterEach(cleanup)

const INLINE_CODE_LINE = {
  type: 'p',
  children: [{ text: 'run ' }, { text: 'ls -la', code: true }, { text: ' now' }],
}

function copiedText(editor: ReturnType<typeof createPlateEditor>) {
  const clipboard = new Map<string, string>()
  editor.tf.setFragmentData({
    setData: (type: string, value: string) => clipboard.set(type, value),
    getData: (type: string) => clipboard.get(type) ?? '',
  } as unknown as DataTransfer)
  return clipboard.get('text/plain')
}

describe('CodeLeaf', () => {
  it('copies the spaces around inline code as typed', () => {
    const editor = createPlateEditor({ plugins: BasicMarksKit, value: [INLINE_CODE_LINE] })
    render(
      <Plate editor={editor}>
        <PlateContent />
      </Plate>,
    )
    act(() => editor.tf.select([]))
    expect(copiedText(editor)).toBe('run ls -la now')
  })
})
