import { render } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { AttachmentDropLine } from '@/features/agent/composer/plate/drag/attachment-drop-line'

describe('AttachmentDropLine', () => {
  it('renders nothing when there is no active drop line', () => {
    const { container } = render(<AttachmentDropLine line={undefined} />)
    expect(container).toBeEmptyDOMElement()
  })

  it.each(['top', 'bottom'] as const)('renders a bar for a %s drop line', (line) => {
    const { container } = render(<AttachmentDropLine line={line} />)
    expect(container.firstElementChild).toHaveAttribute('data-line', line)
  })
})
