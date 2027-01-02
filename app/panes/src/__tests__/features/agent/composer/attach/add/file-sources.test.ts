import { createElement } from 'react'
import { describe, expect, it } from 'vitest'
import { fileSources, itemSource } from '@/features/agent/composer/attach/add/file-sources'

const symbol = (name: string) => ({ kind: 'symbol', name })

describe('fileSources', () => {
  it('opens the pictures, the camera and the files, each with its symbol', () => {
    expect(fileSources().map(({ opens, icon }) => [opens, icon])).toEqual([
      ['photos', symbol('Images')],
      ['camera', symbol('Camera')],
      ['files', symbol('Paperclip')],
    ])
  })
})

describe('itemSource', () => {
  it.each([
    ['its own symbol', undefined, 'At'],
    ['a check once chosen', true, 'Check'],
  ])('offers a menu item with %s', (_case, checked, glyph) => {
    const item = {
      id: 'mention',
      label: 'Mention',
      icon: createElement('i'),
      glyph: 'At',
      checked,
      run: () => {},
    }
    expect(itemSource(item)).toEqual({
      id: 'mention',
      title: 'Mention',
      icon: symbol(glyph),
      opens: 'nothing',
    })
  })
})
