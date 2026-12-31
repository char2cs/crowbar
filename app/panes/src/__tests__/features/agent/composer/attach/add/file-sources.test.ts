import { describe, expect, it } from 'vitest'
import { fileSources, symbol } from '@/features/agent/composer/attach/add/file-sources'

describe('fileSources', () => {
  it('opens the pictures, the camera and the files, each with its symbol', () => {
    expect(fileSources().map(({ opens, icon }) => [opens, icon])).toEqual([
      ['photos', symbol('Images')],
      ['camera', symbol('Camera')],
      ['files', symbol('Paperclip')],
    ])
  })
})
