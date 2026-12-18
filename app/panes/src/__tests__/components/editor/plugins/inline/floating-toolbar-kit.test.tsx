import { render } from '@testing-library/react'
import { Plate, PlateContent, usePlateEditor } from 'platejs/react'
import { describe, expect, it } from 'vitest'
import { FloatingToolbarKit } from '@/components/editor/plugins/inline/floating-toolbar-kit'

function Harness() {
  const editor = usePlateEditor(
    { plugins: FloatingToolbarKit, value: [{ type: 'p', children: [{ text: 'text' }] }] },
    [],
  )
  return (
    <Plate editor={editor}>
      <PlateContent />
    </Plate>
  )
}

describe('FloatingToolbarKit', () => {
  it('keeps its toolbar closed while nothing is selected', () => {
    const { container } = render(<Harness />)
    expect(container.querySelector('[data-slate-editor]')).toBeInTheDocument()
    expect(container.querySelector('[role="toolbar"]')).toBeNull()
  })
})
