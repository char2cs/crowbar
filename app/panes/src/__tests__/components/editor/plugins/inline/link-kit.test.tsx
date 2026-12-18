import { render } from '@testing-library/react'
import { Plate, PlateContent, usePlateEditor } from 'platejs/react'
import { describe, expect, it } from 'vitest'
import { LinkKit } from '@/components/editor/plugins/inline/link-kit'

const VALUE = [
  {
    type: 'p',
    children: [
      { text: 'see ' },
      { type: 'a', url: 'https://example.com', children: [{ text: 'docs' }] },
      { text: '' },
    ],
  },
]

function Harness() {
  const editor = usePlateEditor({ plugins: LinkKit, value: VALUE }, [])
  return (
    <Plate editor={editor}>
      <PlateContent />
    </Plate>
  )
}

describe('LinkKit', () => {
  it('renders a link node as an anchor to its url', () => {
    const { container } = render(<Harness />)
    expect(container.querySelector('a')).toHaveAttribute('href', 'https://example.com/')
  })
})
