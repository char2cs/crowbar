import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { DraftAttachments } from '@/features/agent/composer/attach/staged/draft-attachments'

const files = ['a.txt', 'b.png'].map((name) => new File(['x'], name))

describe('DraftAttachments', () => {
  it('names each file and removes the one asked for', () => {
    const onRemove = vi.fn()
    render(<DraftAttachments files={files} onRemove={onRemove} />)
    expect(screen.getByText('a.txt')).toBeInTheDocument()
    expect(screen.getByText('b.png')).toBeInTheDocument()

    fireEvent.click(screen.getByRole('button', { name: 'Remove b.png' }))

    expect(onRemove).toHaveBeenCalledExactlyOnceWith(1)
  })

  it('draws nothing while no file is chosen', () => {
    const { container } = render(<DraftAttachments files={[]} onRemove={vi.fn()} />)
    expect(container).toBeEmptyDOMElement()
  })
})
