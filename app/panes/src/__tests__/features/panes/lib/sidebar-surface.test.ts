import { describe, expect, it } from 'vitest'
import { sidebarSurfaceOf, sidebarSurfaceRoot } from '@/features/panes/lib/sidebar-surface'

describe('sidebar surface', () => {
  it.each([
    ['editor', 'files'],
    ['markdownPreview', 'files'],
    ['htmlPreview', 'files'],
    ['branchReview', 'git'],
    ['terminal', 'chats'],
    ['browser', 'chats'],
    ['newTabPage', 'chats'],
  ] as const)('shows the %s buffer over the %s sidebar tab', (type, tab) => {
    expect(sidebarSurfaceOf(type)).toBe(tab)
  })

  it('marks a surface root with its sidebar tab and takes it out of the tab order', () => {
    expect(sidebarSurfaceRoot('chats')).toEqual({ 'data-sidebar-surface': 'chats', tabIndex: -1 })
  })
})
