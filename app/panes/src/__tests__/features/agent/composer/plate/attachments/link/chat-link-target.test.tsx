import type { ReactNode } from 'react'
import { renderHook } from '@testing-library/react'
import type { TLinkElement } from 'platejs'
import { describe, expect, it, vi } from 'vitest'
import {
  cardTarget,
  fileLinkFor,
  useChatWorkspace,
<<<<<<< HEAD:app/panes/src/__tests__/features/agent/composer/plate/attachments/chat-link-target.test.tsx
} from '@/features/agent/composer/plate/attachments/link/chat-link-target'
import { MarkdownAssetContext } from '@/features/editor/markdown/plate/asset/markdown-asset'
import type { MarkdownAssetInfo } from '@/features/editor/markdown/plate/asset/markdown-asset-info'
import { openChatFileLink } from '@/features/agent/composer/plate/attachments/link/chat-file-link'
=======
} from '@/features/agent/composer/plate/attachments/link/chat-link-target'
import { MarkdownAssetContext } from '@/features/editor/markdown/plate/asset/markdown-asset'
import type { MarkdownAssetInfo } from '@/features/editor/markdown/plate/asset/markdown-asset-info'
import { openChatFileLink } from '@/features/agent/composer/plate/attachments/link/chat-file-link'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/__tests__/features/agent/composer/plate/attachments/link/chat-link-target.test.tsx

vi.mock('@/features/agent/composer/plate/attachments/link/chat-file-link', async (original) => ({
  ...(await original<
    typeof import('@/features/agent/composer/plate/attachments/link/chat-file-link')
  >()),
  openChatFileLink: vi.fn(),
}))

const link = (url: string) => ({ type: 'a', url, children: [{ text: 'x' }] }) as TLinkElement

function inside(asset: MarkdownAssetInfo | null) {
  return ({ children }: { children: ReactNode }) => (
    <MarkdownAssetContext.Provider value={asset}>{children}</MarkdownAssetContext.Provider>
  )
}

describe('useChatWorkspace', () => {
  it.each<[string, MarkdownAssetInfo | null, string | null]>([
    ['no asset context', null, null],
    ['a document asset', { doc: { authority: 'host', path: '/a.md' } }, null],
    ['a chat asset', { wsId: 'ws1', resolve: async () => null }, 'ws1'],
  ])('is the workspace for %s', (_, asset, expected) => {
    const { result } = renderHook(() => useChatWorkspace(), { wrapper: inside(asset) })

    expect(result.current).toBe(expected)
  })
})

describe('cardTarget', () => {
  it('names the attachment behind a chat attachment link', () => {
    expect(cardTarget(link('chats/c1/attachments/report.pdf'), 'ws1')).toEqual({
      wsId: 'ws1',
      attachmentRef: 'chats/c1/attachments/report.pdf',
      filename: 'report.pdf',
    })
  })

  it.each([
    ['an ordinary link', 'https://example.com', 'ws1'],
    ['an attachment link without a workspace', 'chats/c1/attachments/report.pdf', null],
  ])('is nothing for %s', (_, url, wsId) => {
    expect(cardTarget(link(url), wsId)).toBeNull()
  })
})

describe('fileLinkFor', () => {
  it('is nothing without a workspace', () => {
    expect(fileLinkFor(null, 'docs/a.md')).toBeUndefined()
  })

  it.each([
    ['a relative path', 'docs/a.md', 'docs/a.md'],
    ['a web address', 'https://example.com', undefined],
  ])('gives the href of %s', (_, url, href) => {
    expect(fileLinkFor('ws1', url)?.href).toBe(href)
  })

  it('opens the link in the chat’s workspace', () => {
    fileLinkFor('ws1', 'docs/a.md')?.open('docs/a.md')

    expect(openChatFileLink).toHaveBeenCalledWith('docs/a.md', 'ws1')
  })
})
