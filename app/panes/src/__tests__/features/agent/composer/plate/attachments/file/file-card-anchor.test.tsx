import { render, screen, waitFor } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { ChatMarkdownAssetProvider } from '@/features/agent/composer/plate/attachments/image/chat-markdown-asset-provider'
import { MarkdownMessageStatic } from '@/features/agent/transcript/plate/message/markdown-message-static'
import { resetHostWorld } from '@/__tests__/__fixtures__/entities/remote-host'
import { recordWorkspaceScope } from '@/lib/workspace/scope/workspace-scope'
import { useWorkspaceScopeStore } from '@/lib/workspace/scope/workspace-scope-store'

const LINK = '[report.pdf](chats/c1/attachments/report.pdf)'

beforeEach(() => {
  resetHostWorld()
  useWorkspaceScopeStore.setState(useWorkspaceScopeStore.getInitialState())
  recordWorkspaceScope({ projectId: 'p1', repoId: 'r1', wsId: 'ws1' })
})

function card() {
  render(
    <ChatMarkdownAssetProvider wsId="ws1">
      <MarkdownMessageStatic>{LINK}</MarkdownMessageStatic>
    </ChatMarkdownAssetProvider>,
  )
  return screen.getByText('report.pdf').closest('a')!
}

describe('FileCardAnchor', () => {
  it('labels a sized file with its size once fetched', async () => {
    const fetchMock = vi
      .fn()
      .mockResolvedValue(new Response(null, { status: 200, headers: { 'content-length': '2048' } }))
    vi.stubGlobal('fetch', fetchMock)

    const anchor = card()

    await waitFor(() => expect(anchor).toHaveTextContent('2.00 KB'))
    expect(fetchMock).toHaveBeenCalledWith(expect.any(String), { method: 'HEAD' })
    vi.unstubAllGlobals()
  })

  it.each([
    ['a file of unknown size', () => Promise.resolve(new Response(null, { status: 200 }))],
    ['a file the host refuses', () => Promise.resolve(new Response(null, { status: 404 }))],
    ['a lookup that fails', () => Promise.reject(new Error('down'))],
  ])('shows no size for %s', async (_, answer) => {
    const fetchMock = vi.fn(answer)
    vi.stubGlobal('fetch', fetchMock)

    const anchor = card()

    await waitFor(() => expect(fetchMock).toHaveBeenCalled())
    expect(anchor).toHaveTextContent(/^report\.pdf$/)
    vi.unstubAllGlobals()
  })

  it('links to the attachment on the chat’s host and draws a file icon', () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(new Response(null, { status: 200 })))

    const anchor = card()

    expect(anchor).toHaveAttribute('href', '/v1/spaces/p1/threads/c1/attachments/report.pdf')
    expect(anchor.querySelector('svg')).not.toBeNull()
    vi.unstubAllGlobals()
  })
})
