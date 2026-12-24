import type { ClipboardEvent } from 'react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { inDesktopView } from '@/__tests__/__fixtures__/composer/paste-events'
import { readPictureFromClipboard } from '@/features/agent/composer/plate/editor/clipboard-picture'

const PNG = 'image/png'

function pasted(text = '', items: { type: string }[] = []) {
  const preventDefault = vi.fn()
  const clipboardData = { getData: () => text, items, files: [] }
  const event = { clipboardData, preventDefault } as unknown as ClipboardEvent
  return { event, preventDefault }
}

const picture = () =>
  vi.fn().mockResolvedValue([{ types: [PNG], getType: async () => new Blob(['png']) }])

afterEach(() => vi.unstubAllGlobals())

describe('readPictureFromClipboard', () => {
  it('attaches the picture a desktop view leaves out of the paste event', async () => {
    inDesktopView(picture())
    const attach = vi.fn()
    const { event, preventDefault } = pasted()

    expect(readPictureFromClipboard(event, attach)).toBe(true)

    expect(preventDefault).toHaveBeenCalledTimes(1)
    await vi.waitFor(() => expect(attach).toHaveBeenCalledTimes(1))
    expect(attach.mock.calls[0]?.[0]).toMatchObject([{ name: 'pasted-image.png' }])
  })

  it('never reads when the event carries the text or the picture', () => {
    const read = picture()
    inDesktopView(read)

    expect(readPictureFromClipboard(pasted('short').event, vi.fn())).toBe(false)
    expect(readPictureFromClipboard(pasted('', [{ type: PNG }]).event, vi.fn())).toBe(false)

    expect(read).not.toHaveBeenCalled()
  })

  it('leaves an empty paste alone outside the desktop view', () => {
    const read = picture()
    vi.stubGlobal('navigator', { userAgent: navigator.userAgent, clipboard: { read } })
    const { event, preventDefault } = pasted()

    expect(readPictureFromClipboard(event, vi.fn())).toBe(false)

    expect(read).not.toHaveBeenCalled()
    expect(preventDefault).not.toHaveBeenCalled()
  })

  it('attaches nothing when the clipboard it reads has nothing to give', async () => {
    const read = vi.fn().mockRejectedValue(new Error('empty'))
    inDesktopView(read)
    const attach = vi.fn()

    readPictureFromClipboard(pasted().event, attach)
    await Promise.resolve()

    expect(read).toHaveBeenCalledTimes(1)
    expect(attach).not.toHaveBeenCalled()
  })
})
