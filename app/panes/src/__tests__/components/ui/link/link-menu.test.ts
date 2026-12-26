import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

vi.mock('@/lib/native/external-open', () => ({
  openExternalUrl: vi.fn(async () => {}),
}))

import { openExternalUrl } from '@/lib/native/external-open'
import { handleMarkdownAnchorContextMenu } from '@/components/ui/link/link-menu'
import { toast } from '@/features/window/stores/notice/toast-store'

const win = window as unknown as Record<string, unknown>
const post = vi.fn()
const frames = () => post.mock.calls.map(([text]) => JSON.parse(text as string) as unknown)
const browserTab = (url: string) =>
  expect.objectContaining({ kind: 'pane.open', typeId: 'core.browser', params: {}, url })
const rightClick = () => ({
  preventDefault: vi.fn(),
  stopPropagation: vi.fn(),
  clientX: 12,
  clientY: 34,
})

function choosing(path: number[] | null) {
  return vi.spyOn(globalThis, 'fetch').mockResolvedValue(new Response(JSON.stringify({ path })))
}

function askedMenu(fetchMock: ReturnType<typeof choosing>) {
  const [, init] = fetchMock.mock.calls[0] as [string, RequestInit]
  const body = JSON.parse(init.body as string) as {
    entries: Array<{ label: string }>
    x: number
    y: number
  }
  return { labels: body.entries.map((entry) => entry.label), at: [body.x, body.y] }
}

function stubClipboard(writeText: () => Promise<void>) {
  Object.defineProperty(navigator, 'clipboard', { value: { writeText }, configurable: true })
}

describe('handleMarkdownAnchorContextMenu in a pane of the Crowbar shell', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    post.mockClear()
    win.crowbar = { post, onmessage: null }
    win.__CROWBAR__ = { api: 'crowbar://local', host: 'local' }
  })

  afterEach(() => {
    delete win.crowbar
    delete win.__CROWBAR__
    vi.restoreAllMocks()
  })

  it.each([
    ['https://example.com/docs', ['Open Link', 'Open in Default Browser', 'Copy Link']],
    ['mailto:someone@example.com', ['Open Link', 'Copy Link']],
    ['file:///disk/a%20b.ts', ['Open File', 'Copy Path']],
  ])('pops the shell menu for %s instead of the stock one', async (href, labels) => {
    const fetchMock = choosing(null)
    const e = rightClick()

    handleMarkdownAnchorContextMenu(e, href, null, vi.fn())

    expect(e.preventDefault).toHaveBeenCalledOnce()
    await vi.waitFor(() => expect(fetchMock).toHaveBeenCalledOnce())
    expect(askedMenu(fetchMock)).toEqual({ labels, at: [12, 34] })
  })

  it.each([
    [
      'opens a web link in a browser tab',
      'https://example.com/docs',
      0,
      () => {
        expect(frames()).toEqual([browserTab('https://example.com/docs')])
      },
    ],
    [
      'opens a web link in the default browser',
      'https://example.com/docs',
      1,
      () => {
        expect(openExternalUrl).toHaveBeenCalledExactlyOnceWith('https://example.com/docs')
      },
    ],
    [
      'copies a web link',
      'https://example.com/docs',
      2,
      () => {
        expect(navigator.clipboard.writeText).toHaveBeenCalledExactlyOnceWith(
          'https://example.com/docs',
        )
      },
    ],
    [
      'opens a file link through its file opener',
      'file:///disk/a%20b.ts',
      0,
      (openFile: ReturnType<typeof vi.fn>) => {
        expect(openFile).toHaveBeenCalledExactlyOnceWith('file:///disk/a%20b.ts')
      },
    ],
    [
      'copies a file link as its decoded path',
      'file:///disk/a%20b.ts',
      1,
      () => {
        expect(navigator.clipboard.writeText).toHaveBeenCalledExactlyOnceWith('/disk/a b.ts')
      },
    ],
  ] as const)('%s from its menu', async (_name, href, row, check) => {
    stubClipboard(vi.fn(() => Promise.resolve()))
    const openFile = vi.fn()
    choosing([row])

    handleMarkdownAnchorContextMenu(rightClick(), href, null, openFile)

    await vi.waitFor(() => check(openFile))
  })

  it('says so when the clipboard refuses a copy', async () => {
    stubClipboard(() => Promise.reject(new Error('denied')))
    const error = vi.spyOn(toast, 'error').mockReturnValue('')
    choosing([2])

    handleMarkdownAnchorContextMenu(rightClick(), 'https://example.com/docs', null)

    await vi.waitFor(() =>
      expect(error).toHaveBeenCalledExactlyOnceWith(
        'Could not copy link',
        'https://example.com/docs',
      ),
    )
  })

  it('leaves the menu alone for a link it cannot act on', () => {
    const fetchMock = choosing(null)
    const e = rightClick()

    handleMarkdownAnchorContextMenu(e, 'src/a.ts', null)
    handleMarkdownAnchorContextMenu(e, '#heading', null, vi.fn())
    handleMarkdownAnchorContextMenu(e, null, null)

    expect(e.preventDefault).not.toHaveBeenCalled()
    expect(fetchMock).not.toHaveBeenCalled()
  })
})
