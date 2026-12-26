import { fireEvent, render, screen } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { FileExplorerFilterMenu } from '@/features/file-explorer/components/search/file-explorer-filter-menu'
import { useSettingsStore } from '@/features/settings/stores/settings-store'

const updateSetting = vi.fn()

const withFilters = (settings: object, state: { settings: object }) => ({
  ...state,
  updateSetting,
  settings: { ...state.settings, ...settings },
})

beforeEach(() => {
  updateSetting.mockClear()
  useSettingsStore.setState((state) =>
    withFilters({ showHiddenFilesInFileTree: true, showGitignoredFilesInFileTree: false }, state),
  )
})

describe('FileExplorerFilterMenu', () => {
  it('lists the two visibility filters without a git status entry', () => {
    render(<FileExplorerFilterMenu />)
    fireEvent.click(screen.getByRole('button'))
    expect(screen.getAllByRole('menuitem').map((item) => item.textContent)).toEqual([
      expect.stringContaining('Hidden Files'),
      expect.stringContaining('Gitignored Files'),
    ])
    expect(screen.queryByText('Git Status')).toBeNull()
  })

  it.each([
    { entry: 'Hidden Files', setting: 'showHiddenFilesInFileTree', next: false },
    { entry: 'Gitignored Files', setting: 'showGitignoredFilesInFileTree', next: true },
  ])('flips $setting from the $entry entry', ({ entry, setting, next }) => {
    render(<FileExplorerFilterMenu />)
    fireEvent.click(screen.getByRole('button'))
    fireEvent.click(screen.getByText(entry))
    expect(updateSetting).toHaveBeenCalledWith(setting, next)
  })
})
