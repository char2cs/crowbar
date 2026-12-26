import { knowThread, resetKnownThreads } from '@/__tests__/__fixtures__/workspace/known-threads'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

vi.mock('@/lib/native/external-open', () => ({
  openExternalUrl: vi.fn(async () => {}),
}))

import { openExternalUrl } from '@/lib/native/external-open'
import { expectReported, watchToasts } from '@/__tests__/__fixtures__/daemon/reports'
import { UserFacingError } from '@/lib/errors/user-facing-error'
import { handleMarkdownAnchorClick } from '@/lib/markdown/markdown-link'
import { toast } from '@/features/window/stores/notice/toast-store'
import { installRemoteLoopbackNotice } from '@/features/hosts/lib/remote-loopback-notice'
import {
  loadProjects,
  pairRemoteHost,
  projectOn,
  resetHostWorld,
} from '@/__tests__/__fixtures__/entities/remote-host'

beforeEach(installRemoteLoopbackNotice)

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

  it('tells the user why a link could not be opened', async () => {
    const toasts = watchToasts()
    vi.mocked(openExternalUrl).mockRejectedValueOnce(new UserFacingError('no links here'))

    handleMarkdownAnchorClick(fakeClick(), 'https://example.com/docs', null)

    await vi.waitFor(() => expectReported(toasts, 'Failed to open link', 'no links here'))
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
    resetKnownThreads()
    const info = vi.spyOn(toast, 'info').mockReturnValue('')
    pairRemoteHost('h1', 'Build box')
    loadProjects(projectOn('p', 'h1'))
    knowThread({ projectId: 'p', repoId: 'r', wsId: 'w-remote' })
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
    resetKnownThreads()
    const info = vi.spyOn(toast, 'info').mockReturnValue('')
    pairRemoteHost('h1', 'Build box')
    loadProjects(projectOn('p', 'h1'))
    knowThread({ projectId: 'p', repoId: 'r', wsId: 'w-remote' })

    handleMarkdownAnchorClick(click(), 'http://localhost:3000/', 'w-remote')

    expect(frames()).toEqual([])
    expect(openExternalUrl).not.toHaveBeenCalled()
    expect(info.mock.calls[0][0]).toMatch(/^This link is on Build box, not this computer/)
    resetHostWorld()
  })
})
