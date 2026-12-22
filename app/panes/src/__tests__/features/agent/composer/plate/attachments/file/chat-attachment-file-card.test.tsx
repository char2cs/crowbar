import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { DndScope } from '@/features/agent/chat/dock/dnd-scope'
import { ChatMarkdownAssetProvider } from '@/features/agent/composer/plate/attachments/image/chat-markdown-asset-provider'
import { MarkdownMessage } from '@/features/agent/transcript/plate/message/markdown-message'
import { resetHostWorld } from '@/__tests__/__fixtures__/entities/remote-host'
import { recordWorkspaceScope } from '@/lib/workspace/scope/workspace-scope'
import { useWorkspaceScopeStore } from '@/lib/workspace/scope/workspace-scope-store'

beforeEach(() => {
  resetHostWorld()
  useWorkspaceScopeStore.setState(useWorkspaceScopeStore.getInitialState())
  recordWorkspaceScope({ projectId: 'p1', repoId: 'r1', wsId: 'ws1' })
  vi.stubGlobal('fetch', vi.fn().mockResolvedValue(new Response(null, { status: 200 })))
})

function draw() {
  render(
    <DndScope>
      <ChatMarkdownAssetProvider wsId="ws1">
        <MarkdownMessage>{'[report.pdf](chats/c1/attachments/report.pdf)'}</MarkdownMessage>
      </ChatMarkdownAssetProvider>
    </DndScope>,
  )
}

describe('ChatAttachmentFileCard', () => {
  it('draws the file card with its filename and a link to the attachment', () => {
    draw()

    expect(screen.getByText('report.pdf').closest('a')).toHaveAttribute(
      'href',
      '/v1/spaces/p1/threads/c1/attachments/report.pdf',
    )
  })

  it.each([/reorder this attachment/i, /remove this attachment/i])(
    'offers a control to %s',
    (name) => {
      draw()

      expect(screen.getByRole('button', { name })).toBeInTheDocument()
    },
  )

  it('removes the card from the message', async () => {
    draw()

    await userEvent.setup().click(screen.getByRole('button', { name: /remove this attachment/i }))

    expect(screen.queryByText('report.pdf')).toBeNull()
  })
})
