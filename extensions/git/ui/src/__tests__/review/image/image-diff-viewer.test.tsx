import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { listed } from '@/__tests__/__fixtures__/listed'
import { ImageDiffViewer } from '@/review/image/image-diff-viewer'

const OLD = 'T0xE'
const NEW = 'TkVX'

function sources(): string[] {
  return screen.getAllByRole('img').map((img) => img.getAttribute('src') ?? '')
}

describe('ImageDiffViewer', () => {
  it.each([
    { status: 'modified', images: { old: OLD, new: NEW }, labels: ['Removed', 'Added'] },
    { status: 'added', images: { old: null, new: NEW }, labels: ['New Image'] },
    { status: 'untracked', images: { old: null, new: NEW }, labels: ['New Image'] },
    { status: 'deleted', images: { old: OLD, new: null }, labels: ['Removed Image'] },
  ] as const)('shows a $status image', ({ status, images, labels }) => {
    const file = listed('logo.png', { status })
    render(<ImageDiffViewer file={file} images={{ ...images, tooLarge: false }} />)

    labels.forEach((label) => expect(screen.getByText(label)).toBeTruthy())
    expect(sources()).toHaveLength(labels.length)
    sources().forEach((src) => expect(src.startsWith('data:image/')).toBe(true))
  })

  it('zooms within its limits', () => {
    const images = { old: OLD, new: NEW, tooLarge: false }
    render(<ImageDiffViewer file={listed('logo.png')} images={images} />)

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
