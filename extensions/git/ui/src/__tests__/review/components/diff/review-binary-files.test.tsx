import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { ReviewBinaryFiles } from '@/review/components/diff/review-binary-files'
import type { ReviewFileEntry } from '@/review/types/review-file-entry'

function binaryFile(path: string) {
  return {
    file_path: path,
    is_new: true,
    is_deleted: false,
    is_renamed: false,
    lines: [],
    new_blob_base64: 'TkVX',
  }
}

function entry(path: string, kind: ReviewFileEntry['kind']): ReviewFileEntry {
  return { path, kind, file: binaryFile(path) }
}

describe('ReviewBinaryFiles', () => {
  it('lists every binary file by kind', () => {
    render(
      <ReviewBinaryFiles entries={[entry('logo.png', 'image'), entry('data.bin', 'binary')]} />,
    )

    expect(screen.getByText('logo.png')).toBeTruthy()
    expect(screen.getByText('Image')).toBeTruthy()
    expect(screen.getByText('data.bin')).toBeTruthy()
    expect(screen.getByText('Binary file')).toBeTruthy()
  })

  it('previews an image on demand and has nothing to open for other binaries', () => {
    render(
      <ReviewBinaryFiles entries={[entry('logo.png', 'image'), entry('data.bin', 'binary')]} />,
    )
    expect(screen.queryByRole('img')).toBeNull()

    fireEvent.click(screen.getByRole('button', { name: /logo\.png/ }))

    expect(screen.getByRole('img', { name: 'logo.png' })).toBeTruthy()
    expect(screen.queryByRole('button', { name: /data\.bin/ })).toBeNull()
  })
})
