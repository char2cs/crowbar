import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { MarkdownViewButton } from '@/features/editor/markdown/plate/view/markdown-view-button'

describe('MarkdownViewButton', () => {
  it.each([
    ['rich', 'View markdown source'],
    ['source', 'View rich editor'],
  ] as const)('labels the %s view button %s', (view, label) => {
    render(<MarkdownViewButton view={view} onClick={() => {}} />)
    expect(screen.getByRole('button', { name: label })).toBeInTheDocument()
  })

  it('calls onClick when pressed', async () => {
    const onClick = vi.fn()
    render(<MarkdownViewButton view="rich" onClick={onClick} />)
    await userEvent.click(screen.getByRole('button'))
    expect(onClick).toHaveBeenCalledOnce()
  })
})
