import { act, renderHook } from '@testing-library/react'
import { beforeEach, describe, expect, it } from 'vitest'
import { useRowBadge } from '@/features/agent/composer/flow/use-row-badge'
import { NO_DRAFT, type DraftTarget } from '@/entries/document/draft-target'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { seedChatPaneRecord } from '@/__tests__/__fixtures__/panes/view-state'
import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/panes/window-pane-store'
import { putEntities, resetEntities } from '@/__tests__/__fixtures__/entities/sidebar-entities'
import { folderRecord, threadRecord } from '@/__tests__/__fixtures__/entities/space-entities'

const at = (over: Partial<DraftTarget>) => ({ ...NO_DRAFT, spaceId: 's1', ...over })
const style = (label: string, icon?: string) => ({ label, icon })

beforeEach(() => {
  resetWindowPaneStoreForTests()
  resetEntities()
  seedChatPaneRecord(windowPaneStore, 'p1', 'draft-1', null)
})

function badgeAt(target: DraftTarget) {
  windowPaneStore.getState().paneActions.holdDraftTarget('draft-1', target)
  return renderHook(() => useRowBadge('p1'))
}

describe('useRowBadge', () => {
  it.each([
    ['a row with an icon', style('Release', 'tree-structure'), 'tree-structure'],
    ['a row without one', style('Release'), 'folder'],
    ['a row drawn with a picture', style('Release', 'image:a1'), 'folder'],
    ['a row marked with an emoji', style('Release', '🚀'), '🚀'],
  ])('names %s', (_, drawn, icon) => {
    putEntities('folder', [folderRecord({ id: 'f1', style: drawn })])
    expect(badgeAt(at({ folderId: 'f1' })).result.current).toEqual({ icon, label: 'Release' })
  })

  it.each([
    ['the thread it goes under', at({ parentThreadId: 't1' }), { icon: 'chat', label: 'Fix it' }],
    ['no row in the Space’s root', at({}), null],
    ['no row that is not listed', at({ folderId: 'gone' }), null],
    ['no row without a name', at({ folderId: 'bare' }), null],
  ])('names %s', (_, target, expected) => {
    putEntities('thread', [threadRecord({ thread: 't1', title: 'Fix it' })])
    putEntities('folder', [folderRecord({ id: 'bare', style: {} })])
    expect(badgeAt(target).result.current).toEqual(expected)
  })

  it('names a row that is listed after the box opened', () => {
    const { result } = badgeAt(at({ folderId: 'f1' }))
    expect(result.current).toBeNull()
    act(() => putEntities('folder', [folderRecord({ id: 'f1', style: style('Release') })]))
    expect(result.current?.label).toBe('Release')
  })
})
