import { act, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import {
  projectDTO,
  putEntities,
  resetEntities,
} from '@/__tests__/__fixtures__/entities/sidebar-entities'
import { folderRecord } from '@/__tests__/__fixtures__/entities/space-entities'
import { seedChatPaneRecord } from '@/__tests__/__fixtures__/panes/view-state'
import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/panes/window-pane-store'
import { PlaceChip } from '@/features/agent/composer/new-thread-footer/place-chip'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'

const target = { spaceId: 's1', folderId: '', parentThreadId: '', mode: 'new' as const }
const onPlace = vi.fn()
const onSettled = vi.fn()

function startIn(over: Partial<typeof target> = {}) {
  act(() => {
    windowPaneStore.getState().paneActions.holdDraftTarget('draft-1', { ...target, ...over })
  })
}

const draw = (picks = onPlace as typeof onPlace | undefined) =>
  render(<PlaceChip paneId="p1" onPlace={picks} onSettled={onSettled} />)

beforeEach(() => {
  resetEntities()
  resetWindowPaneStoreForTests()
  seedChatPaneRecord(windowPaneStore, 'p1', 'draft-1', null)
  onPlace.mockReset()
  onSettled.mockReset()
  putEntities('space', [projectDTO({ id: 's1', name: 'Inventory' })])
  startIn()
})

describe('PlaceChip', () => {
  it.each([
    { name: 'a space without folders', folders: [], over: {} },
    { name: 'a thread under another', folders: ['shop'], over: { parentThreadId: 't1' } },
  ])('only names the space for $name', ({ folders, over }) => {
    putEntities(
      'folder',
      folders.map((id) => folderRecord({ id })),
    )
    startIn(over)
    draw()
    expect(screen.getByText('Inventory')).toBeInTheDocument()
    expect(screen.queryByRole('button')).toBeNull()
  })

  it('says nothing when a folder was opened, whose own choices name it', () => {
    putEntities('folder', [folderRecord({ id: 'shop' })])
    startIn({ folderId: 'shop' })
    const { container } = draw()
    expect(container).toBeEmptyDOMElement()
  })

  it('offers the first folders of the space and hands over the one that is picked', async () => {
    putEntities('folder', [
      folderRecord({ id: 'shop' }),
      folderRecord({ id: 'inner', parentId: 'shop' }),
    ])
    draw()
    await userEvent.click(screen.getByRole('button', { name: 'Place' }))
    const offered = screen.getAllByRole('option').map((option) => option.textContent)
    expect(offered).toEqual(['Inventory', 'shop'])
    await userEvent.click(screen.getByRole('option', { name: 'shop' }))
    expect(onPlace).toHaveBeenCalledExactlyOnceWith('shop')
    expect(onSettled).toHaveBeenCalledOnce()
  })

  it('stays after a folder was picked, so that the way back is there', async () => {
    putEntities('folder', [folderRecord({ id: 'shop' })])
    draw()
    startIn({ folderId: 'shop' })
    await userEvent.click(screen.getByRole('button', { name: 'Place' }))
    await userEvent.click(screen.getByRole('option', { name: 'Inventory' }))
    expect(onPlace).toHaveBeenCalledExactlyOnceWith('')
  })
})
