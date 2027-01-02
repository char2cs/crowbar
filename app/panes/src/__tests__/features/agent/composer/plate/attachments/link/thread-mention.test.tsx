import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { fireEvent, render, screen } from '@testing-library/react'
import { enterShell, leaveShell } from '@/__tests__/__fixtures__/shell/in-shell'
import { resetHostWorld } from '@/__tests__/__fixtures__/entities/remote-host'
import { seedHomeTree } from '@/__tests__/__fixtures__/entities/sidebar-entities'
import { ChatMarkdownAssetProvider } from '@/features/agent/composer/plate/attachments/image/chat-markdown-asset-provider'
import { MarkdownMessage } from '@/features/agent/transcript/plate/message/markdown-message'
import { MarkdownMessageStatic } from '@/features/agent/transcript/plate/message/markdown-message-static'
import { toast } from '@/features/window/stores/notice/toast-store'

const post = vi.fn()

beforeEach(() => {
  resetHostWorld()
  const chat = (id: string) => ({ id, title: id, order: 0, repoId: '' })
  seedHomeTree('p1', { chats: [chat('t1'), chat('t2')] })
  post.mockReset()
  enterShell().post = post
})
afterEach(leaveShell)

describe.each([
  ['a settled message', MarkdownMessageStatic],
  ['a live message', MarkdownMessage],
])('ThreadMention in %s', (_, Message) => {
  const mention = (threadId: string) => {
    render(
      <ChatMarkdownAssetProvider wsId="t1">
        <Message>{`see [Explain the ledger](chats/${threadId})`}</Message>
      </ChatMarkdownAssetProvider>,
    )
    return screen.getByRole('link', { name: 'Explain the ledger' })
  }

  it('shows the name and opens the thread on a tap', () => {
    fireEvent.click(mention('t2'))
    expect(post).toHaveBeenCalledExactlyOnceWith(expect.stringContaining('"threadId":"t2"'))
  })

  it('says so when that thread was removed, and opens nothing', () => {
    const info = vi.spyOn(toast, 'info').mockReturnValue('')
    fireEvent.click(mention('gone'))
    expect(info).toHaveBeenCalledExactlyOnceWith('That thread was removed')
    expect(post).not.toHaveBeenCalled()
    info.mockRestore()
  })
})
