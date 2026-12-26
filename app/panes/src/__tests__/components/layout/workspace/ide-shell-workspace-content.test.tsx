import { render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'

vi.mock('@tanstack/react-router', () => ({ Outlet: () => <div data-testid="outlet" /> }))
vi.mock('@/features/tabs/components/bar/view-tabs-row', () => ({
  ViewTabsRow: () => <div data-testid="view-tabs" />,
}))
vi.mock('@/features/workspace/components/workspace-host', () => ({
  WorkspaceHost: (props: { activeWsId: string | null; paneWsIds: string[] }) => (
    <div data-testid="host" data-active={props.activeWsId} data-panes={props.paneWsIds.join(',')} />
  ),
}))

import { IdeShellWorkspaceContent } from '@/components/layout/workspace/ide-shell-workspace-content'

const props = {
  effectiveActiveWorkspaceId: 'ws-1',
  paneWsIds: ['ws-1', 'ws-2'],
  viewWsIds: ['ws-1'],
}

describe('IdeShellWorkspaceContent', () => {
  it('hosts the active workspace and the routed outlet', () => {
    render(<IdeShellWorkspaceContent {...props} />)

    expect(screen.getByTestId('host')).toHaveAttribute('data-active', 'ws-1')
    expect(screen.getByTestId('host')).toHaveAttribute('data-panes', 'ws-1,ws-2')
    expect(screen.getByTestId('outlet')).toBeInTheDocument()
  })

  it.each([
    [undefined, true],
    [true, true],
    [false, false],
  ])('with showViewTabs %s the view tabs row shows: %s', (showViewTabs, shown) => {
    render(<IdeShellWorkspaceContent {...props} showViewTabs={showViewTabs} />)

    expect(screen.queryByTestId('view-tabs') !== null).toBe(shown)
  })
})
