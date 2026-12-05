import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

vi.mock('@/lib/external-open', () => ({
  openExternalUrl: vi.fn(async () => {}),
}))

import { openExternalUrl } from '@/lib/external-open'
import { handleMarkdownAnchorClick, handleMarkdownAnchorContextMenu } from '@/lib/markdown-link'
import { toast } from '@/features/window/stores/toast-store'
import { recordWorkspaceScope } from '@/lib/workspace-scope'
import {
  loadProjects,
  pairRemoteHost,
  projectOn,
  resetHostWorld,
} from '@/__tests__/__fixtures__/remote-host'
import { useWorkspaceScopeStore } from '@/lib/workspace-scope-store'

function fakeClick() {
  return { preventDefault: vi.fn(), stopPropagation: vi.fn(), metaKey: false, ctrlKey: false }
}

describe('external link classification', () => {
  it.each([
    ['https://example.com', true],
    ['http://example.com', true],
    ['HTTPS://EXAMPLE.COM', true],
    ['mailto:someone@example.com', true],
    ['tel:+15551234567', true],
    ['//cdn.example.com/logo.png', true],
    ['./relative/spec.md', false],
    ['../up-one/readme.md', false],
    ['/abs/path.md', false],
    ['#heading-anchor', false],
  ])('click on %s opens in the OS browser=%s', (url, expected) => {
    vi.clearAllMocks()
    handleMarkdownAnchorClick(fakeClick(), url, null)
    expect(vi.mocked(openExternalUrl).mock.calls.length).toBe(expected ? 1 : 0)
  })
})

describe('handleMarkdownAnchorClick', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('opens an external URL in the OS browser and cancels the in-app navigation', () => {
    const e = fakeClick()
    handleMarkdownAnchorClick(e, 'https://example.com/docs', null)

    expect(e.preventDefault).toHaveBeenCalledOnce()
    expect(e.stopPropagation).toHaveBeenCalledOnce()
    expect(openExternalUrl).toHaveBeenCalledWith('https://example.com/docs')
  })

  it('opens a protocol-relative link as https', () => {
    handleMarkdownAnchorClick(fakeClick(), '//cdn.example.com/logo.png', null)

    expect(openExternalUrl).toHaveBeenCalledExactlyOnceWith('https://cdn.example.com/logo.png')
  })

  it('still cancels the webview navigation for a non-external link but does not shell-open it', () => {
    const e = fakeClick()
    handleMarkdownAnchorClick(e, './notes/spec.md', null)

    expect(e.preventDefault).toHaveBeenCalledOnce()
    expect(openExternalUrl).not.toHaveBeenCalled()
  })

  it('hands a non-external link to the file opener, and a web link never', () => {
    const openFile = vi.fn()
    handleMarkdownAnchorClick(fakeClick(), 'src/a.ts', null, openFile)
    handleMarkdownAnchorClick(fakeClick(), 'https://example.com', null, openFile)

    expect(openFile).toHaveBeenCalledExactlyOnceWith('src/a.ts')
  })

  it('does nothing when there is no href', () => {
    const e = fakeClick()
    handleMarkdownAnchorClick(e, null, null)

    expect(e.preventDefault).not.toHaveBeenCalled()
    expect(openExternalUrl).not.toHaveBeenCalled()
  })

  it('does not open a loopback link from a workspace on another host', () => {
    resetHostWorld()
    useWorkspaceScopeStore.setState(useWorkspaceScopeStore.getInitialState())
    const info = vi.spyOn(toast, 'info').mockReturnValue('')
    pairRemoteHost('h1', 'Build box')
    loadProjects(projectOn('p', 'h1'))
    recordWorkspaceScope({ projectId: 'p', repoId: 'r', wsId: 'w-remote' })
    const e = fakeClick()

    handleMarkdownAnchorClick(e, 'http://localhost:3000/', 'w-remote')

    expect(e.preventDefault).toHaveBeenCalledOnce()
    expect(openExternalUrl).not.toHaveBeenCalled()
    expect(info.mock.calls[0][0]).toMatch(/^This link is on Build box, not this computer/)
    info.mockRestore()
    resetHostWorld()
  })
})

describe('a link in a pane of the Crowbar shell', () => {
  const win = window as unknown as Record<string, unknown>
  const post = vi.fn()
  const frames = () => post.mock.calls.map(([text]) => JSON.parse(text as string) as unknown)
  const browserTab = (url: string) =>
    expect.objectContaining({ kind: 'pane.open', typeId: 'core.browser', params: {}, url })
  const click = (keys: { metaKey?: boolean; ctrlKey?: boolean } = {}) => ({
    ...fakeClick(),
    ...keys,
  })
  const rightClick = () => ({ ...fakeClick(), clientX: 12, clientY: 34 })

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

  it('opens a web link in a Crowbar browser tab on a plain click', () => {
    handleMarkdownAnchorClick(click(), 'https://example.com/docs', null)
    handleMarkdownAnchorClick(click(), '//cdn.example.com/a.png', null)

    expect(frames()).toEqual([
      browserTab('https://example.com/docs'),
      browserTab('https://cdn.example.com/a.png'),
    ])
    expect(openExternalUrl).not.toHaveBeenCalled()
  })

  it.each([{ metaKey: true }, { ctrlKey: true }])(
    'opens a web link in the default browser on %o click',
    (keys) => {
      handleMarkdownAnchorClick(click(keys), 'https://example.com/docs', null)

      expect(openExternalUrl).toHaveBeenCalledExactlyOnceWith('https://example.com/docs')
      expect(frames()).toEqual([])
    },
  )

  it.each(['mailto:someone@example.com', 'tel:+15551234567'])(
    'hands %s to the system on a plain click',
    (href) => {
      handleMarkdownAnchorClick(click(), href, null)

      expect(openExternalUrl).toHaveBeenCalledExactlyOnceWith(href)
      expect(frames()).toEqual([])
    },
  )

  it('opens no browser tab for a loopback link from a workspace on another host', () => {
    resetHostWorld()
    useWorkspaceScopeStore.setState(useWorkspaceScopeStore.getInitialState())
    const info = vi.spyOn(toast, 'info').mockReturnValue('')
    pairRemoteHost('h1', 'Build box')
    loadProjects(projectOn('p', 'h1'))
    recordWorkspaceScope({ projectId: 'p', repoId: 'r', wsId: 'w-remote' })

    handleMarkdownAnchorClick(click(), 'http://localhost:3000/', 'w-remote')

    expect(frames()).toEqual([])
    expect(openExternalUrl).not.toHaveBeenCalled()
    expect(info.mock.calls[0][0]).toMatch(/^This link is on Build box, not this computer/)
    resetHostWorld()
  })

  function choosing(path: number[] | null) {
    return vi.spyOn(globalThis, 'fetch').mockResolvedValue(new Response(JSON.stringify({ path })))
  }

  const askedLabels = (fetchMock: ReturnType<typeof choosing>) => {
    const [, init] = fetchMock.mock.calls[0] as [string, RequestInit]
    const body = JSON.parse(init.body as string) as {
      entries: Array<{ label: string }>
      x: number
      y: number
    }
    return { labels: body.entries.map((entry) => entry.label), at: [body.x, body.y] }
  }

  it('pops the shell menu for a web link instead of the stock one', async () => {
    const fetchMock = choosing(null)
    const e = rightClick()

    handleMarkdownAnchorContextMenu(e, 'https://example.com/docs', null)

    expect(e.preventDefault).toHaveBeenCalledOnce()
    await vi.waitFor(() => expect(fetchMock).toHaveBeenCalledOnce())
    expect(askedLabels(fetchMock)).toEqual({
      labels: ['Open Link', 'Open in Default Browser', 'Copy Link'],
      at: [12, 34],
    })
  })

  it.each([
    [0, () => expect(frames()).toEqual([browserTab('https://example.com/docs')])],
    [1, () => expect(openExternalUrl).toHaveBeenCalledExactlyOnceWith('https://example.com/docs')],
  ])('runs web link menu row %i', async (row, check) => {
    choosing([row])
    handleMarkdownAnchorContextMenu(rightClick(), 'https://example.com/docs', null)
    await vi.waitFor(check)
  })

  it('copies a web link from its menu', async () => {
    const writeText = vi.fn(() => Promise.resolve())
    Object.defineProperty(navigator, 'clipboard', { value: { writeText }, configurable: true })
    choosing([2])

    handleMarkdownAnchorContextMenu(rightClick(), 'https://example.com/docs', null)

    await vi.waitFor(() =>
      expect(writeText).toHaveBeenCalledExactlyOnceWith('https://example.com/docs'),
    )
  })

  it('offers to open or copy a file link, through its file opener', async () => {
    const writeText = vi.fn(() => Promise.resolve())
    Object.defineProperty(navigator, 'clipboard', { value: { writeText }, configurable: true })
    const openFile = vi.fn()
    const fetchMock = choosing([0])

    handleMarkdownAnchorContextMenu(rightClick(), 'file:///disk/a%20b.ts', null, openFile)
    await vi.waitFor(() =>
      expect(openFile).toHaveBeenCalledExactlyOnceWith('file:///disk/a%20b.ts'),
    )
    expect(askedLabels(fetchMock).labels).toEqual(['Open File', 'Copy Path'])

    choosing([1])
    handleMarkdownAnchorContextMenu(rightClick(), 'file:///disk/a%20b.ts', null, openFile)
    await vi.waitFor(() => expect(writeText).toHaveBeenCalledExactlyOnceWith('/disk/a b.ts'))
  })

  it('leaves the menu alone for a link it cannot act on', () => {
    const fetchMock = choosing(null)
    const e = rightClick()

    handleMarkdownAnchorContextMenu(e, 'src/a.ts', null)
    handleMarkdownAnchorContextMenu(e, null, null)

    expect(e.preventDefault).not.toHaveBeenCalled()
    expect(fetchMock).not.toHaveBeenCalled()
  })
})
