import { render, screen } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { ChatMarkdownAssetProvider } from '@/features/agent/composer/plate/attachments/image/chat-markdown-asset-provider'
import { MarkdownMessageStatic } from '@/features/agent/transcript/plate/message/markdown-message-static'
import { resetHostWorld } from '@/__tests__/__fixtures__/entities/remote-host'
import { recordWorkspaceScope } from '@/lib/workspace/scope/workspace-scope'
import { useWorkspaceScopeStore } from '@/lib/workspace/scope/workspace-scope-store'

beforeEach(() => {
  resetHostWorld()
  useWorkspaceScopeStore.setState(useWorkspaceScopeStore.getInitialState())
  recordWorkspaceScope({ projectId: 'p1', repoId: 'r1', wsId: 'ws1' })
  vi.stubGlobal('fetch', vi.fn().mockResolvedValue(new Response(null, { status: 200 })))
})

function link(markdown: string, name: string, inChat = true) {
  const message = <MarkdownMessageStatic>{markdown}</MarkdownMessageStatic>
  render(
    inChat ? <ChatMarkdownAssetProvider wsId="ws1">{message}</ChatMarkdownAssetProvider> : message,
  )
  return screen.getByText(name).closest('a')!
}

describe('ChatLinkElementStatic', () => {
  it('draws a chat attachment as a file card with an icon', () => {
    const anchor = link('[report.pdf](chats/c1/attachments/report.pdf)', 'report.pdf')

    expect(anchor.querySelector('svg')).not.toBeNull()
    expect(anchor).toHaveAttribute('href', '/v1/spaces/p1/threads/c1/attachments/report.pdf')
  })

  it.each([
    ['a web link', '[docs](https://example.com)', 'docs', true, 'https://example.com/'],
    ['a relative file link', '[notes](docs/notes.md)', 'notes', true, 'docs/notes.md'],
    [
      'an attachment link outside a chat',
      '[report.pdf](chats/c1/attachments/report.pdf)',
      'report.pdf',
      false,
      null,
    ],
  ])('draws %s as an ordinary link', (_, markdown, name, inChat, href) => {
    const anchor = link(markdown, name, inChat)

    expect(anchor.querySelector('svg')).toBeNull()
    expect(anchor.getAttribute('href')).toBe(href)
  })
})
