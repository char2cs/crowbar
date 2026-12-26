import { render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { ChatThreadHeaderView } from '@/features/tabs/components/header/chat-thread-header-view'
import type { ChatHeaderModel } from '@/features/tabs/hooks/chat-header-model'

function model(over: Partial<ChatHeaderModel> = {}): ChatHeaderModel {
  return { title: 'Fix pricing', working: false, lead: null, route: null, ...over }
}

describe('ChatThreadHeaderView', () => {
  it.each([
    {
      name: 'names the chat and the project route under its icon',
      over: {
        lead: { kind: 'project' as const, project: { id: 'p1', name: 'Rabbyte' } },
        route: { kind: 'project' as const, name: 'Rabbyte' },
      },
      icon: 'chat-thread-header-project-icon',
      route: 'Rabbyte',
    },
    {
      name: 'draws the chat glyph when the project is unknown',
      over: {},
      icon: 'chat-thread-header-chat-icon',
      route: null,
    },
    {
      name: 'names the branch and its counts in place of the project',
      over: {
        lead: { kind: 'project' as const, project: { id: 'p1', name: 'Rabbyte' } },
        route: { kind: 'project' as const, name: 'Rabbyte' },
        branch: { name: 'feat/x', added: '+12', deleted: '-3' },
      },
      icon: 'chat-thread-header-project-icon',
      route: 'feat/x +12 -3',
    },
  ])('$name', ({ over, icon, route }) => {
    render(<ChatThreadHeaderView model={model(over)} />)
    expect(screen.getByTestId('chat-thread-header-title')).toHaveTextContent('Fix pricing')
    expect(screen.getByTestId(icon)).toBeInTheDocument()
    const routeEl = screen.queryByTestId('chat-thread-header-route')
    expect(routeEl?.textContent ?? null).toBe(route)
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
