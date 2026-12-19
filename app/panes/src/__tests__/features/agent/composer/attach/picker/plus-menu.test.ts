import { afterEach, describe, expect, it, vi } from 'vitest'
import {
  ATTACH_SHORTCUT_LABEL,
  isAttachShortcut,
  PASTE_SHORTCUT_LABEL,
  readClipboardImages,
<<<<<<< HEAD:app/panes/src/__tests__/features/agent/composer/lib/plus-menu.test.ts
} from '@/features/agent/composer/attach/picker/plus-menu'
import { IS_MAC } from '@/lib/bridge/platform'
=======
} from '@/features/agent/composer/attach/picker/plus-menu'
import { IS_MAC } from '@/lib/bridge/platform'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/__tests__/features/agent/composer/attach/picker/plus-menu.test.ts

const primary = (init: object) => (IS_MAC ? { metaKey: true, ...init } : { ctrlKey: true, ...init })
const press = (init: object) => ({
  key: 'u',
  metaKey: false,
  ctrlKey: false,
  shiftKey: false,
  altKey: false,
  ...init,
})

afterEach(() => vi.unstubAllGlobals())

describe('shortcut labels', () => {
  it('name the platform’s primary modifier', () => {
    expect(ATTACH_SHORTCUT_LABEL).toBe(IS_MAC ? '⌘U' : 'Ctrl+U')
    expect(PASTE_SHORTCUT_LABEL).toBe(IS_MAC ? '⌘V' : 'Ctrl+V')
  })
})

describe('isAttachShortcut', () => {
  it.each([
    ['the primary modifier and u', primary({}), true],
    ['the primary modifier and capital U', primary({ key: 'U' }), true],
    ['no modifier', {}, false],
    ['another key', primary({ key: 'v' }), false],
    ['with shift', primary({ shiftKey: true }), false],
    ['with alt', primary({ altKey: true }), false],
    ['the other platform’s modifier', IS_MAC ? { ctrlKey: true } : { metaKey: true }, false],
  ])('on %s is %s', (_, init, expected) => {
    expect(isAttachShortcut(press(init))).toBe(expected)
  })
})

describe('readClipboardImages', () => {
  function clipboard(items: { types: string[]; blob?: Blob }[]) {
    const read = vi
      .fn()
      .mockResolvedValue(
        items.map(({ types, blob }) => ({ types, getType: vi.fn().mockResolvedValue(blob) })),
      )
    vi.stubGlobal('navigator', { clipboard: { read } })
  }

  it('turns image entries into named files and skips the rest', async () => {
    clipboard([
      { types: ['text/plain'] },
      { types: ['text/html', 'image/png'], blob: new Blob(['x'], { type: 'image/png' }) },
    ])

    const files = await readClipboardImages()

    expect(files.map((file) => [file.name, file.type])).toEqual([['pasted-image.png', 'image/png']])
  })

  it('returns nothing for an empty clipboard', async () => {
    clipboard([])

    await expect(readClipboardImages()).resolves.toEqual([])
  })
})
