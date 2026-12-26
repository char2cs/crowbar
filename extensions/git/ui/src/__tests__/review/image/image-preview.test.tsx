import { render, screen } from '@testing-library/react'
import { request } from '@crowbar/pane-sdk'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { ImagePreview } from '@/review/image/image-preview'
import type { GitDiff } from '@/review/file/git-diff'

vi.mock('@crowbar/pane-sdk', () => ({ request: vi.fn(), events: { on: vi.fn(() => () => {}) } }))

const requestMock = vi.mocked(request)

const SCOPE = { wsId: 'ws-1' }

const FILE: GitDiff = {
  file_path: 'logo.png',
  is_new: false,
  is_deleted: false,
  is_renamed: false,
  is_image: true,
  lines: [],
}

function serve(data: string | null, tooLarge = false) {
  requestMock.mockResolvedValue({ data, next: 0, too_large: tooLarge })
}

function preview() {
  render(<ImagePreview file={FILE} fileName="logo.png" scope={SCOPE} />)
}

beforeEach(() => {
  requestMock.mockReset()
})

describe('ImagePreview', () => {
  it('shows it is loading until the picture arrives', () => {
    requestMock.mockReturnValue(new Promise(() => {}))

    preview()

    expect(screen.getByRole('status').textContent).toBe('Loading')
    expect(screen.queryByRole('img')).toBeNull()
  })

  it('shows the picture on both sides once it is read', async () => {
    serve('TkVX')

    preview()

    const pictures = await screen.findAllByRole('img')
    expect(pictures.map((picture) => picture.getAttribute('alt'))).toEqual([
      'logo.png (old)',
      'logo.png (new)',
    ])
    expect(screen.queryByRole('status')).toBeNull()
  })

  it.each([
    {
      name: 'a picture over the limit',
      arrange: () => serve(null, true),
      message: 'File side too large',
    },
    {
      name: 'a picture that could not be read',
      arrange: () => requestMock.mockRejectedValue(new Error('no')),
      message: 'Image unavailable',
    },
  ])('says so for $name', async ({ arrange, message }) => {
    arrange()

    preview()

    expect(await screen.findByText(message)).toBeTruthy()
    expect(screen.queryByRole('img')).toBeNull()
  })
})
