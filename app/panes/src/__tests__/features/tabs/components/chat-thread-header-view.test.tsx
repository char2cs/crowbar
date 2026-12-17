import { render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { ChatThreadHeaderView } from '@/features/tabs/components/chat-thread-header-view'
import type { ChatHeaderModel } from '@/features/tabs/hooks/chat-header-model'

function model(over: Partial<ChatHeaderModel> = {}): ChatHeaderModel {
  return { title: 'Fix pricing', working: false, lead: null, route: null, ...over }
}

describe('ChatThreadHeaderView', () => {
  it('names the chat and the project route under its icon', () => {
    const project = { id: 'p1', name: 'Rabbyte' }
    render(
      <ChatThreadHeaderView
        model={model({
          lead: { kind: 'project', project },
          route: { kind: 'project', name: 'Rabbyte' },
        })}
      />,
    )
    expect(screen.getByTestId('chat-thread-header-title')).toHaveTextContent('Fix pricing')
    expect(screen.getByTestId('chat-thread-header-route')).toHaveTextContent('Rabbyte')
    expect(screen.getByTestId('chat-thread-header-project-icon')).toBeInTheDocument()
  })

  it('draws the chat glyph when the project is unknown', () => {
    render(<ChatThreadHeaderView model={model({})} />)
    expect(screen.getByTestId('chat-thread-header-chat-icon')).toBeInTheDocument()
    expect(screen.queryByTestId('chat-thread-header-route')).not.toBeInTheDocument()
  })

  it('leaves the glyph out while the title is pending, and passes a double click on', () => {
    const onDoubleClick = vi.fn()
    render(<ChatThreadHeaderView model={model({ title: null })} onDoubleClick={onDoubleClick} />)
    expect(screen.queryByTestId('chat-thread-header-glyph')).not.toBeInTheDocument()
    screen
      .getByTestId('chat-thread-header')
      .dispatchEvent(new MouseEvent('dblclick', { bubbles: true }))
    expect(onDoubleClick).toHaveBeenCalledOnce()
  })
})
