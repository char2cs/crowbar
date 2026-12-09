import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { ImageDiffViewer } from '@/review/components/diff/image-diff-viewer'
import type { GitDiff } from '@/review/types/git-diff'

const OLD = 'T0xE'
const NEW = 'TkVX'

function image(overrides: Partial<GitDiff>): GitDiff {
  return {
    file_path: 'logo.png',
    is_new: false,
    is_deleted: false,
    is_renamed: false,
    lines: [],
    is_image: true,
    old_blob_base64: OLD,
    new_blob_base64: NEW,
    ...overrides,
  }
}

function sources(): string[] {
  return screen.getAllByRole('img').map((img) => img.getAttribute('src') ?? '')
}

describe('ImageDiffViewer', () => {
  it.each([
    { name: 'a changed image', diff: image({}), labels: ['Removed', 'Added'], images: 2 },
    {
      name: 'a new image',
      diff: image({ is_new: true, old_blob_base64: undefined }),
      labels: ['New Image'],
      images: 1,
    },
    {
      name: 'a deleted image',
      diff: image({ is_deleted: true, new_blob_base64: undefined }),
      labels: ['Removed Image'],
      images: 1,
    },
  ])('shows $name', ({ diff, labels, images }) => {
    render(<ImageDiffViewer diff={diff} fileName="logo.png" />)

    labels.forEach((label) => expect(screen.getByText(label)).toBeTruthy())
    expect(sources()).toHaveLength(images)
    sources().forEach((src) => expect(src.startsWith('data:image/')).toBe(true))
  })

  it('zooms within its limits', () => {
    render(<ImageDiffViewer diff={image({})} fileName="logo.png" />)

    fireEvent.click(screen.getByRole('button', { name: 'Zoom in' }))
    expect(screen.getByText('125%')).toBeTruthy()

    Array.from({ length: 20 }, () =>
      fireEvent.click(screen.getByRole('button', { name: 'Zoom out' })),
    )
    expect(screen.getByText('25%')).toBeTruthy()
    expect((screen.getByRole('button', { name: 'Zoom out' }) as HTMLButtonElement).disabled).toBe(
      true,
    )
  })
})
