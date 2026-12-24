import { fireEvent, render, screen } from '@testing-library/react'
import { request } from '@crowbar/pane-sdk'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { ReviewBinaryFiles } from '@/review/image/review-binary-files'
import type { GitDiff } from '@/review/file/git-diff'
import type { ReviewFileEntry } from '@/review/file/review-file-entry'

vi.mock('@crowbar/pane-sdk', () => ({ request: vi.fn(), events: { on: vi.fn(() => () => {}) } }))

const requestMock = vi.mocked(request)

const OLD = 'T0xE'

const NEW = 'TkVX'

const SCOPE = { wsId: 'ws-1' }

function entry(
  path: string,
  kind: ReviewFileEntry['kind'],
  overrides: Partial<GitDiff> = {},
): ReviewFileEntry {
  const file: GitDiff = {
    file_path: path,
    is_new: false,
    is_deleted: false,
    is_renamed: false,
    lines: [],
    ...overrides,
  }
  return { path, kind, file }
}

function answer(old: string | null, next: string | null, tooLarge = false) {
  return { old_blob_base64: old, new_blob_base64: next, too_large: tooLarge }
}

function open(path: string) {
  fireEvent.click(screen.getByRole('button', { name: new RegExp(path.replace('.', '\\.')) }))
}

function sources(): string[] {
  return screen.getAllByRole('img').map((img) => img.getAttribute('src') ?? '')
}

beforeEach(() => {
  requestMock.mockReset()
})

describe('ReviewBinaryFiles', () => {
  it('lists every binary file by kind without reading any of them', () => {
    render(
      <ReviewBinaryFiles
        scope={SCOPE}
        entries={[entry('logo.png', 'image'), entry('data.bin', 'binary')]}
      />,
    )

    expect(screen.getByText('logo.png')).toBeTruthy()
    expect(screen.getByText('Image')).toBeTruthy()
    expect(screen.getByText('data.bin')).toBeTruthy()
    expect(screen.getByText('Binary file')).toBeTruthy()
    expect(screen.queryByRole('button', { name: /data\.bin/ })).toBeNull()
    expect(requestMock).not.toHaveBeenCalled()
  })

  it.each([
    {
      name: 'both sides of a changed image',
      overrides: {},
      reply: answer(OLD, NEW),
      shown: [OLD, NEW],
    },
    {
      name: 'only the new side of an added image',
      overrides: { is_new: true },
      reply: answer(null, NEW),
      shown: [NEW],
    },
    {
      name: 'only the old side of a deleted image',
      overrides: { is_deleted: true },
      reply: answer(OLD, null),
      shown: [OLD],
    },
  ])('reads and shows $name once opened', async ({ overrides, reply, shown }) => {
    requestMock.mockResolvedValue(reply)
    render(<ReviewBinaryFiles scope={SCOPE} entries={[entry('logo.png', 'image', overrides)]} />)

    open('logo.png')

    await screen.findAllByRole('img')
    expect(sources()).toEqual(shown.map((blob) => `data:image/*;base64,${blob}`))
    expect(requestMock).toHaveBeenCalledWith('git.diff', {
      workspace: 'ws-1',
      view: 'images',
      path: 'logo.png',
    })
  })

  it('reads the old side of a renamed image from its old path, within the commit', async () => {
    requestMock.mockResolvedValue(answer(OLD, NEW))
    const renamed = entry('mark.svg', 'image', { is_renamed: true, old_path: 'logo.png' })
    render(<ReviewBinaryFiles scope={{ wsId: 'ws-1', commit: 'abc' }} entries={[renamed]} />)

    open('mark.svg')

    await screen.findAllByRole('img')
    expect(sources()).toEqual([`data:image/*;base64,${OLD}`, `data:image/svg+xml;base64,${NEW}`])
    expect(requestMock).toHaveBeenCalledWith('git.diff', {
      workspace: 'ws-1',
      commit: 'abc',
      view: 'images',
      path: 'mark.svg',
      oldPath: 'logo.png',
    })
  })

  it.each([
    {
      name: 'an image over the limit',
      reply: () => answer(null, null, true),
      text: 'File side too large',
    },
    {
      name: 'a failed read',
      reply: () => Promise.reject(new Error('no')),
      text: 'Image unavailable',
    },
  ])('says so for $name', async ({ reply, text }) => {
    requestMock.mockImplementation(async () => reply())
    render(<ReviewBinaryFiles scope={SCOPE} entries={[entry('logo.png', 'image')]} />)

    open('logo.png')

    expect(await screen.findByText(text)).toBeTruthy()
    expect(screen.queryByRole('img')).toBeNull()
  })
})
