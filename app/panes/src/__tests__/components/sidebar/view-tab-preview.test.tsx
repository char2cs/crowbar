import { describe, expect, it } from 'vitest'
import { render, screen } from '@testing-library/react'
import { ViewTabPreview } from '@/components/sidebar/view-tab-preview'
import type { SidebarRow } from '@/components/sidebar/types/sidebar-row'

const row: SidebarRow = {
  id: 'chat-1',
  kind: 'chat',
  parentId: null,
  order: 0,
  label: 'Chat One',
  ownsWorktree: false,
  workspaceId: 'ws-1',
  working: false,
  hasView: false,
}

describe('ViewTabPreview', () => {
  it.each([160, 240])('draws the row title in a tab %ipx wide', (width) => {
    const { container } = render(<ViewTabPreview row={row} width={width} />)

    expect(screen.getByText('Chat One')).toBeInTheDocument()
    expect(container.firstElementChild).toHaveStyle({ width: `${width}px` })
  })
})
