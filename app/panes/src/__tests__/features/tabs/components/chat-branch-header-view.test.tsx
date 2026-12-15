import { render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { ChatBranchHeaderView } from '@/features/tabs/components/chat-branch-header-view'
import type { ChatHeaderModel } from '@/features/tabs/hooks/chat-header-model'

function model(over: Partial<ChatHeaderModel> = {}): ChatHeaderModel {
  return { title: 'Fix pricing', working: false, isThread: false, lead: null, route: null, ...over }
}

describe('ChatBranchHeaderView', () => {
  it('names the chat and the project route under its icon', () => {
    const project = { id: 'p1', name: 'Rabbyte' }
    render(
      <ChatBranchHeaderView
        model={model({
          lead: { kind: 'project', project },
          route: { kind: 'project', name: 'Rabbyte' },
        })}
      />,
    )
    expect(screen.getByTestId('chat-branch-header-title')).toHaveTextContent('Fix pricing')
    expect(screen.getByTestId('chat-branch-header-route')).toHaveTextContent('Rabbyte')
    expect(screen.getByTestId('chat-branch-header-project-icon')).toBeInTheDocument()
  })

  it.each([
    ['a thread', { isThread: true }, 'chat-branch-header-chat-icon'],
    ['a chat', { isThread: false }, 'chat-branch-header-branch-icon'],
  ])('draws the glyph of %s when the project is unknown', (_name, over, glyph) => {
    render(<ChatBranchHeaderView model={model(over)} />)
    expect(screen.getByTestId(glyph)).toBeInTheDocument()
    expect(screen.queryByTestId('chat-branch-header-route')).not.toBeInTheDocument()
  })

  it('leaves the glyph out while the title is pending, and passes a double click on', () => {
    const onDoubleClick = vi.fn()
    render(<ChatBranchHeaderView model={model({ title: null })} onDoubleClick={onDoubleClick} />)
    expect(screen.queryByTestId('chat-branch-header-glyph')).not.toBeInTheDocument()
    screen
      .getByTestId('chat-branch-header')
      .dispatchEvent(new MouseEvent('dblclick', { bubbles: true }))
    expect(onDoubleClick).toHaveBeenCalledOnce()
  })
})
