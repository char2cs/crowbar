import { act, renderHook, waitFor } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { usePlaceMention } from '@/features/agent/hooks/prompt-assist/use-place-mention'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import * as files from '@/features/files/file-tree-api'
import { putEntities } from '@/__tests__/__fixtures__/entities/sidebar-entities'
import {
  projectDTO,
  resetEntities,
  seedProjects,
} from '@/__tests__/__fixtures__/entities/sidebar-entities'
import { folderRecord, threadRecord } from '@/__tests__/__fixtures__/entities/space-entities'
import { seedChatPaneRecord } from '@/__tests__/__fixtures__/panes/view-state'
import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/panes/window-pane-store'

function mount(folderId: string, parentThreadId: string) {
  seedChatPaneRecord(windowPaneStore, 'p1', 'draft-1', null)
  windowPaneStore.getState().paneActions.holdDraftTarget('draft-1', {
    spaceId: 'p1',
    folderId,
    parentThreadId,
    mode: 'new',
  })
  return renderHook(() =>
    usePlaceMention({ paneId: 'p1', draftId: 'draft-1', hostId: 'local', editor: () => null }),
  )
}

beforeEach(() => {
  vi.restoreAllMocks()
  resetWindowPaneStoreForTests()
  resetEntities()
  seedProjects([projectDTO({ id: 'p1', name: 'Shop' })])
  putEntities('folder', [
    folderRecord({ id: 'plain', spaceId: 'p1' }),
    folderRecord({ id: 'branch', spaceId: 'p1', path: '/work/branch', forThread: 'keyed' }),
    folderRecord({ id: 'empty', spaceId: 'p1', path: '/work/empty' }),
    folderRecord({ id: 'inside', spaceId: 'p1', parentId: 'branch' }),
  ])
  putEntities('thread', [
    threadRecord({ thread: 'keyed', spaceId: 'p1' }),
    threadRecord({ thread: 'above', spaceId: 'p1' }),
  ])
  vi.spyOn(files, 'fetchFileTree').mockResolvedValue([])
})

describe('usePlaceMention', () => {
  it.each([
    ['the space', '', '', 'p1'],
    ['a folder of the space’s own files', 'plain', '', 'p1'],
    ['a branch folder', 'branch', '', 'keyed'],
    ['a folder inside a branch folder', 'inside', '', 'keyed'],
    ['a thread to go under', '', 'above', 'above'],
  ])('lists the files of %s', async (_case, folderId, parentThreadId, key) => {
    const { result } = mount(folderId, parentThreadId)

    act(() => result.current.mention.noteQuery(''))

    await waitFor(() => expect(files.fetchFileTree).toHaveBeenCalledWith(key, undefined))
    expect(result.current.reason).toBeUndefined()
  })

  it('says a branch folder without a thread has no files to list yet', () => {
    const { result } = mount('empty', '')

    act(() => result.current.mention.noteQuery(''))

    expect(result.current.reason).toMatch(/once it has a thread/)
    expect(files.fetchFileTree).not.toHaveBeenCalled()
  })
})
