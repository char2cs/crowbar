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

    expect(onRemove).toHaveBeenCalledExactlyOnceWith(1, files[1])
  })

  it.each([
    ['says of each that it waits', 'Waiting', 2],
    ['says nothing more of a file that does not', undefined, 0],
  ])('%s', (_case, note, shown) => {
    render(<DraftAttachments files={files} note={note} onRemove={vi.fn()} />)
    expect(screen.queryAllByText('Waiting')).toHaveLength(shown)
  })

  it('draws nothing while no file is chosen', () => {
    const { container } = render(<DraftAttachments files={[]} onRemove={vi.fn()} />)
    expect(container).toBeEmptyDOMElement()
  })
})
