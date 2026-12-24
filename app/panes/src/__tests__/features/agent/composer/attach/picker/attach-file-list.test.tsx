import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { AttachFileList } from '@/features/agent/composer/attach/picker/attach-file-list'
import type { Staged } from '@/features/agent/composer/attach/staged/staged'

const item = (patch: Partial<Staged>): Staged => ({
  id: 1,
  name: 'a.png',
  bytes: 2048,
  status: 'done',
  ...patch,
})

describe('AttachFileList', () => {
  it('draws nothing without files', () => {
    const { container } = render(<AttachFileList items={[]} onRemove={vi.fn()} />)

    expect(container).toBeEmptyDOMElement()
  })

  it.each<[string, Staged, string]>([
    ['uploaded', item({}), '2.00 KB · Uploaded'],
    ['refused', item({ status: 'bad', problem: 'too large' }), '2.00 KB · too large'],
    ['mid-upload', item({ status: 'uploading', loaded: 1024 }), '1.00 KB of 2.00 KB · Uploading…'],
  ])('notes a %s row', (_, staged, note) => {
    render(<AttachFileList items={[staged]} onRemove={vi.fn()} />)

    expect(screen.getByText('a.png')).toBeInTheDocument()
    expect(screen.getByText(note)).toBeInTheDocument()
  })

  it.each([
    ['half-way', 1024, 50],
    ['just started', 0, 0],
  ])('reports the progress of an upload %s as %i percent', (_, loaded, percent) => {
    render(<AttachFileList items={[item({ status: 'uploading', loaded })]} onRemove={vi.fn()} />)

    expect(screen.getByRole('progressbar', { name: 'Uploading a.png' })).toHaveAttribute(
      'aria-valuenow',
      String(percent),
    )
  })

  it('shows indeterminate progress before any byte is reported', () => {
    render(<AttachFileList items={[item({ status: 'uploading' })]} onRemove={vi.fn()} />)

    expect(screen.getByRole('progressbar')).not.toHaveAttribute('aria-valuenow')
  })

  it('shows no progress for a finished upload', () => {
    render(<AttachFileList items={[item({})]} onRemove={vi.fn()} />)

    expect(screen.queryByRole('progressbar')).toBeNull()
  })

  it('retries a failed upload and removes a row by its id', async () => {
    const retry = vi.fn()
    const onRemove = vi.fn()
    const user = userEvent.setup()
    render(
      <AttachFileList
        items={[item({ id: 7, status: 'bad', problem: 'x', retry })]}
        onRemove={onRemove}
      />,
    )

    await user.click(screen.getByRole('button', { name: 'Retry' }))
    await user.click(screen.getByRole('button', { name: 'Remove a.png' }))

    expect(retry).toHaveBeenCalledTimes(1)
    expect(onRemove).toHaveBeenCalledWith(7)
  })

  it('offers no retry for a row that cannot be retried', () => {
    render(<AttachFileList items={[item({})]} onRemove={vi.fn()} />)

    expect(screen.queryByRole('button', { name: 'Retry' })).toBeNull()
  })
})
