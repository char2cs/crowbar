import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { AttachmentControls } from '@/features/agent/composer/plate/drag/attachment-controls'

describe('AttachmentControls', () => {
  it('renders a grab affordance and a delete affordance', () => {
    render(<AttachmentControls onDelete={vi.fn()} />)
    expect(screen.getByRole('button', { name: /reorder/i })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: /remove this attachment/i })).toBeInTheDocument()
  })

  it('calls onDelete on delete click', () => {
    const onDelete = vi.fn()
    render(<AttachmentControls onDelete={onDelete} />)
    fireEvent.click(screen.getByRole('button', { name: /remove this attachment/i }))
    expect(onDelete).toHaveBeenCalledTimes(1)
  })
})
