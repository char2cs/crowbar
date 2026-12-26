import { render, screen } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { SelectionCluster } from '@/features/agent/controls/provider/selection-cluster'
import { resetChatStore, writeChat } from '@/__tests__/__fixtures__/chat/agent-chat'

const platform = vi.hoisted(() => ({ mobile: false }))
vi.mock('@/lib/shell/platform', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@/lib/shell/platform')>()),
  get IS_MOBILE() {
    return platform.mobile
  },
}))
beforeEach(() => {
  resetChatStore()
  writeChat({ id: 'c1', permissionLevel: 'trusted' })
})
afterEach(() => {
  platform.mobile = false
})

const permission = { wsId: 'w1', chatId: 'c1', levels: ['guarded' as const, 'trusted' as const] }

describe('SelectionCluster', () => {
  it('carries the permission chip on the desktop, after the model', () => {
    render(
      <SelectionCluster
        providers={[]}
        model=""
        effort=""
        permission={permission}
        onSelectionChange={vi.fn()}
      />,
    )
    expect(screen.getByTestId('chat-permission-level-chip')).toHaveTextContent('Trusted')
  })

  it('leaves the level to the model sheet on the phone', () => {
    platform.mobile = true
    render(
      <SelectionCluster
        providers={[]}
        model=""
        effort=""
        permission={permission}
        onSelectionChange={vi.fn()}
      />,
    )
    expect(screen.queryByTestId('chat-permission-level-chip')).not.toBeInTheDocument()
  })
})
